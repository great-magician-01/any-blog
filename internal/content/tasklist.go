package content

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// normalizeTaskLists 在 bluemonday 清洗之后重排任务列表 DOM：
// 统一成同时满足阅读页样式与 TipTap TaskList/TaskItem 解析的规范结构，并去掉空的 label / span 外壳。
// 结构仅使用清洗白名单已有的标签与属性，重复执行结果保持一致（幂等）。
func normalizeTaskLists(src string) string {
	ctx := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	nodes, err := html.ParseFragment(strings.NewReader(src), ctx)
	if err != nil {
		return src
	}
	root := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	for _, n := range nodes {
		detachNode(n)
		root.AppendChild(n)
	}

	normalizeTaskListsInChildren(root)

	var buf bytes.Buffer
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		if err := html.Render(&buf, c); err != nil {
			return src
		}
	}
	return buf.String()
}

func normalizeTaskListsInChildren(parent *html.Node) {
	for c := parent.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		normalizeTaskListsInChildren(c)
		if c.Data == "ul" && isTaskListUL(c) {
			normalizeOneTaskList(c)
		}
	}
}

func isTaskListUL(ul *html.Node) bool {
	if v, ok := getAttr(ul, "data-type"); ok && v == "taskList" {
		return true
	}
	for c := ul.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || c.Data != "li" {
			continue
		}
		if v, ok := getAttr(c, "data-type"); ok && v == "taskItem" {
			return true
		}
		if findTaskInput(c) != nil {
			return true
		}
	}
	return false
}

func normalizeOneTaskList(ul *html.Node) {
	var items []*html.Node
	var extras []*html.Node
	for c := ul.FirstChild; c != nil; {
		next := c.NextSibling
		if c.Type == html.ElementNode {
			if c.Data == "li" {
				items = append(items, normalizeOneTaskItem(c))
			} else {
				detachNode(c)
				extras = append(extras, c)
			}
		}
		c = next
	}
	for ul.FirstChild != nil {
		ul.RemoveChild(ul.FirstChild)
	}
	ul.Attr = []html.Attribute{
		{Key: "data-type", Val: "taskList"},
		{Key: "class", Val: "task-list"},
	}
	for _, item := range items {
		detachNode(item)
		ul.AppendChild(item)
	}
	for _, extra := range extras {
		detachNode(extra)
		ul.AppendChild(extra)
	}
}

func normalizeOneTaskItem(li *html.Node) *html.Node {
	inp := findTaskInput(li)
	checked := false
	if v, ok := getAttr(li, "data-checked"); ok && (v == "true" || v == "") {
		checked = true
	}
	if inp != nil {
		if _, ok := getAttr(inp, "checked"); ok {
			checked = true
		}
	}

	inputAttrs := []html.Attribute{{Key: "type", Val: "checkbox"}}
	if checked {
		inputAttrs = append(inputAttrs, html.Attribute{Key: "checked", Val: ""})
	}
	inputNode := &html.Node{Type: html.ElementNode, DataAtom: atom.Input, Data: "input", Attr: inputAttrs}
	contentDiv := buildTaskContentDiv(li)

	checkedVal := "false"
	if checked {
		checkedVal = "true"
	}
	li.Attr = []html.Attribute{
		{Key: "data-type", Val: "taskItem"},
		{Key: "class", Val: "task-list-item"},
		{Key: "data-checked", Val: checkedVal},
	}
	for li.FirstChild != nil {
		li.RemoveChild(li.FirstChild)
	}
	li.AppendChild(inputNode)
	li.AppendChild(contentDiv)
	return li
}

// buildTaskContentDiv 克隆 li 的现有内容并剔除复选框、label 外壳与装饰空 span；不触碰嵌套列表内部。
func buildTaskContentDiv(li *html.Node) *html.Node {
	frag := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	for c := li.FirstChild; c != nil; c = c.NextSibling {
		frag.AppendChild(cloneHTMLNode(c))
	}
	cleanTaskContentNodes(frag)

	div := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	for frag.FirstChild != nil {
		c := frag.FirstChild
		frag.RemoveChild(c)
		div.AppendChild(c)
	}
	flattenSingleInnerDiv(div)
	trimDivEdgeWhitespace(div)
	wrapInlineRunsInParagraphs(div)
	if div.FirstChild == nil {
		div.AppendChild(&html.Node{Type: html.ElementNode, DataAtom: atom.P, Data: "p"})
	}
	return div
}

func cleanTaskContentNodes(parent *html.Node) {
	for c := parent.FirstChild; c != nil; {
		next := c.NextSibling
		if c.Type == html.ElementNode {
			switch c.Data {
			case "input":
				parent.RemoveChild(c)
			case "ul", "ol":
				// 嵌套列表已由递归规范化处理，保留其复选框与结构
			case "label":
				cleanTaskContentNodes(c)
				for child := c.FirstChild; child != nil; {
					cn := child.NextSibling
					c.RemoveChild(child)
					parent.InsertBefore(child, next)
					child = cn
				}
				parent.RemoveChild(c)
			case "span":
				cleanTaskContentNodes(c)
				if !hasMeaningfulContent(c) {
					parent.RemoveChild(c)
				}
			default:
				cleanTaskContentNodes(c)
			}
		}
		c = next
	}
}

func hasMeaningfulContent(n *html.Node) bool {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data) != ""
	}
	if n.Type == html.ElementNode {
		switch n.Data {
		case "br", "img", "hr", "video", "audio", "iframe", "ul", "ol", "table", "pre":
			return true
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if hasMeaningfulContent(c) {
			return true
		}
	}
	return false
}

func findTaskInput(n *html.Node) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		if c.Data == "ul" || c.Data == "ol" {
			continue
		}
		if c.Data == "input" {
			return c
		}
		if found := findTaskInput(c); found != nil {
			return found
		}
	}
	return nil
}

func flattenSingleInnerDiv(div *html.Node) {
	var elems []*html.Node
	onlyWhitespaceText := true
	for c := div.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			elems = append(elems, c)
		} else if c.Type != html.TextNode || strings.TrimSpace(c.Data) != "" {
			onlyWhitespaceText = false
		}
	}
	if len(elems) == 1 && elems[0].Data == "div" && onlyWhitespaceText {
		inner := elems[0]
		for child := inner.FirstChild; child != nil; {
			next := child.NextSibling
			inner.RemoveChild(child)
			div.InsertBefore(child, inner)
			child = next
		}
		div.RemoveChild(inner)
	}
}

func trimDivEdgeWhitespace(div *html.Node) {
	for div.FirstChild != nil && div.FirstChild.Type == html.TextNode && strings.TrimSpace(div.FirstChild.Data) == "" {
		div.RemoveChild(div.FirstChild)
	}
	for div.LastChild != nil && div.LastChild.Type == html.TextNode && strings.TrimSpace(div.LastChild.Data) == "" {
		div.RemoveChild(div.LastChild)
	}
	if div.FirstChild != nil && div.FirstChild.Type == html.TextNode {
		div.FirstChild.Data = strings.TrimLeft(div.FirstChild.Data, " \t\r\n")
	}
}

func wrapInlineRunsInParagraphs(div *html.Node) {
	var children []*html.Node
	for c := div.FirstChild; c != nil; c = c.NextSibling {
		children = append(children, c)
	}
	for _, c := range children {
		div.RemoveChild(c)
	}

	flushParagraph := func(inline *[]*html.Node) {
		if len(*inline) == 0 {
			return
		}
		p := &html.Node{Type: html.ElementNode, DataAtom: atom.P, Data: "p"}
		for _, n := range *inline {
			p.AppendChild(n)
		}
		div.AppendChild(p)
		*inline = nil
	}

	var inline []*html.Node
	for _, c := range children {
		if isInlineHTMLNode(c) {
			inline = append(inline, c)
		} else {
			flushParagraph(&inline)
			div.AppendChild(c)
		}
	}
	flushParagraph(&inline)
}

func isInlineHTMLNode(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return true
	}
	switch n.Data {
	case "p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "blockquote", "pre", "table", "figure", "hr", "audio", "video", "iframe":
		return false
	default:
		return true
	}
}

func cloneHTMLNode(n *html.Node) *html.Node {
	c := &html.Node{
		Type:     n.Type,
		Data:     n.Data,
		DataAtom: n.DataAtom,
	}
	if len(n.Attr) > 0 {
		c.Attr = append([]html.Attribute(nil), n.Attr...)
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		c.AppendChild(cloneHTMLNode(child))
	}
	return c
}

func detachNode(n *html.Node) {
	if n.Parent != nil {
		n.Parent.RemoveChild(n)
	}
}

func getAttr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}
