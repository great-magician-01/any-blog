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
