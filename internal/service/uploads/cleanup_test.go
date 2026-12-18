package uploads

import (
	"reflect"
	"testing"
)

func TestReferencedUploadPaths(t *testing.T) {
	md := "![图](/uploads/2026/12/0123456789abcdef.mp3) 和 /uploads/2026/12/0123456789abcdef.mp3"
	html := "<video src=\"/uploads/2026/12/fedcba9876543210.mp4\"></video> /uploads/2026/12/not-a-hash.png /other/uploads/2026/12/0123456789abcdef.mp3"
	got := ReferencedUploadPaths(md, html)
	want := []string{"/uploads/2026/12/0123456789abcdef.mp3", "/uploads/2026/12/fedcba9876543210.mp4"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReferencedUploadPaths() = %v, want %v", got, want)
	}
}
