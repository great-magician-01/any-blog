package content

import (
	"strings"
	"testing"
)

func TestSanitizeHTMLTaskListRoundTripStructure(t *testing.T) {
	in := `<ul data-type="taskList"><li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked=""><span></span></label><div><p>已完成事项</p></div></li><li data-checked="false" data-type="taskItem"><label><input type="checkbox"><span></span></label><div><p>待办事项</p></div></li></ul>`
	out := SanitizeHTML(in)

	for _, want := range []string{
		`<ul data-type="taskList" class="task-list">`,
		`data-type="taskItem"`,
		`class="task-list-item"`,
		`data-checked="true"`,
		`data-checked="false"`,
		`<input type="checkbox" checked=""/><div><p>已完成事项</p></div>`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("normalized task list missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<label") || strings.Contains(out, "<span></span>") || strings.Contains(out, "disabled") {
		t.Fatalf("task list should strip label wrapper, empty span and disabled attr:\n%s", out)
	}
	if again := SanitizeHTML(out); again != out {
		t.Fatalf("task list sanitization must be idempotent:\nfirst:  %s\nsecond: %s", out, again)
	}
}

func TestRenderMarkdownTaskListCanonicalHTML(t *testing.T) {
	out := RenderMarkdown("- [x] 已完成\n- [ ] 待完成")
	for _, want := range []string{
		`<ul data-type="taskList" class="task-list">`,
		`data-type="taskItem"`,
		`data-checked="true"`,
		`<div><p>已完成</p></div>`,
		`<div><p>待完成</p></div>`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("markdown task list missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "disabled") {
		t.Fatalf("markdown task list checkboxes should not be washed-out disabled inputs:\n%s", out)
	}
	if again := SanitizeHTML(out); again != out {
		t.Fatalf("markdown task list must be idempotent under SanitizeHTML:\n%s\n%s", out, again)
	}
}

func TestOrdinaryListsAreNotConvertedToTasks(t *testing.T) {
	ul := SanitizeHTML("<ul><li>普通一</li><li>普通二</li></ul>")
	if strings.Contains(ul, "taskList") || strings.Contains(ul, `class="task-list"`) {
		t.Fatalf("ordinary list must not become task list: %s", ul)
	}
	ol := RenderMarkdown("1. 第一步\n2. 第二步")
	if !strings.Contains(ol, "<ol>") || strings.Contains(ol, "taskList") {
		t.Fatalf("ordered list should stay ordered list: %s", ol)
	}
}

func TestNestedTaskListKeepsChildCheckboxes(t *testing.T) {
	in := `<ul data-type="taskList"><li data-type="taskItem" data-checked="false"><label><input type="checkbox"><span></span></label><div><p>外层</p><ul data-type="taskList"><li data-type="taskItem" data-checked="true"><label><input type="checkbox" checked><span></span></label><div><p>内层</p></div></li></ul></div></li></ul>`
	out := SanitizeHTML(in)
	if got := strings.Count(out, `<input type="checkbox"`); got != 2 {
		t.Fatalf("nested task checkboxes should be preserved (want 2, got %d): %s", got, out)
	}
	if !strings.Contains(out, "<div><p>内层</p></div>") {
		t.Fatalf("nested task text missing: %s", out)
	}
	if again := SanitizeHTML(out); again != out {
		t.Fatalf("nested task list must be idempotent:\n%s\n%s", out, again)
	}
}

func TestTaskListNormalizationKeepsXSSStripped(t *testing.T) {
	in := `<ul data-type="taskList" onclick="alert(1)"><li data-type="taskItem" data-checked="false" onmouseover="alert(1)"><label><input type="checkbox" onchange="alert(1)"><span></span></label><div><p>安全</p><script>alert(1)</script><input type="text" value="bad"></div></li></ul>`
	out := SanitizeHTML(in)
	for _, bad := range []string{"onclick", "onmouseover", "onchange", "<script", `type="text"`, "alert(1)"} {
		if strings.Contains(strings.ToLower(out), bad) {
			t.Fatalf("unsafe content %q survived task normalization: %s", bad, out)
		}
	}
	if !strings.Contains(out, "安全") {
		t.Fatalf("task text lost: %s", out)
	}
}
