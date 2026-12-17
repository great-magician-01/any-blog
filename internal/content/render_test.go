package content

import (
	"strings"
	"testing"
)

func TestSanitizeHTMLAllowsMedia(t *testing.T) {
	in := `<p>试听</p><audio controls src="/uploads/2026/12/a.mp3"></audio><video controls preload="metadata" playsinline poster="/uploads/2026/12/p.jpg" width="640" src="/uploads/2026/12/b.mp4"></video>`
	out := SanitizeHTML(in)
	for _, want := range []string{
		"<audio", "controls", `src="/uploads/2026/12/a.mp3"`,
		"<video", `preload="metadata"`, `poster="/uploads/2026/12/p.jpg"`,
		`src="/uploads/2026/12/b.mp4"`, "playsinline",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("sanitized html missing %q: %s", want, out)
		}
	}
}

func TestSanitizeHTMLStripsDangerousMediaAttrs(t *testing.T) {
	in := `<video controls src="javascript:alert(1)" onerror="alert(1)"></video><audio src="data:text/html,x" autoplay></audio><script>alert(1)</script>`
	out := SanitizeHTML(in)
	for _, bad := range []string{"javascript:", "onerror", "data:text/html", "<script", "autoplay"} {
		if strings.Contains(strings.ToLower(out), bad) {
			t.Errorf("sanitized html should not contain %q: %s", bad, out)
		}
	}
}

func TestRenderMarkdownKeepsMediaHTML(t *testing.T) {
	src := "# 标题\n\n<video controls preload=\"metadata\" src=\"/uploads/2026/12/b.mp4\"></video>\n\n<audio controls src=\"/uploads/2026/12/a.mp3\"></audio>\n"
	out := RenderMarkdown(src)
	for _, want := range []string{"<h1", "<video", "<audio", `src="/uploads/2026/12/b.mp4"`, `src="/uploads/2026/12/a.mp3"`} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered markdown missing %q: %s", want, out)
		}
	}
}

func TestSanitizeHTMLHardensLinksAndIframes(t *testing.T) {
	in := `<p><a href="https://example.com" target="_blank" rel="opener">链接</a></p>` +
		`<iframe src="https://player.bilibili.com/player.html?bvid=BV1xx" sandbox="allow-scripts allow-top-navigation" allowfullscreen></iframe>` +
		`<iframe src="https://evil.example/embed"></iframe>` +
		`<input type="text" value="x"><input type="checkbox" checked disabled>`
	out := SanitizeHTML(in)
	if !strings.Contains(out, `rel="nofollow noreferrer noopener"`) {
		t.Errorf("links should get fixed rel nofollow noreferrer noopener: %s", out)
	}
	if !strings.Contains(out, `sandbox="allow-scripts allow-same-origin allow-presentation"`) {
		t.Errorf("allowed iframe should get fixed sandbox: %s", out)
	}
	if strings.Contains(out, "allow-top-navigation") {
		t.Errorf("caller supplied sandbox tokens must be removed: %s", out)
	}
	if strings.Contains(out, "evil.example") {
		t.Errorf("non-whitelisted iframe should be removed: %s", out)
	}
	if strings.Contains(out, `type="text"`) {
		t.Errorf("non-checkbox input type should be removed: %s", out)
	}
	if !strings.Contains(out, `type="checkbox"`) {
		t.Errorf("task list checkbox should be preserved: %s", out)
	}
	again := SanitizeHTML(out)
	if strings.Count(again, "sandbox=") != 1 {
		t.Errorf("sandbox injection should be idempotent: %s", again)
	}
}

func TestRenderMarkdownHardensRawIframe(t *testing.T) {
	out := RenderMarkdown("<iframe src=\"https://www.youtube.com/embed/abc\"></iframe>")
	if !strings.Contains(out, `sandbox="allow-scripts allow-same-origin allow-presentation"`) {
		t.Errorf("markdown iframe should be sandboxed: %s", out)
	}
}
