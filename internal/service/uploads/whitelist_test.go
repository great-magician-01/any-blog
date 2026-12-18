package uploads

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/gabriel-vasile/mimetype"
	"github.com/great-magician-01/any-blog/internal/entity"
)

func TestNewWhitelistDefault(t *testing.T) {
	w, err := newWhitelist(nil)
	if err != nil {
		t.Fatalf("default whitelist: %v", err)
	}
	for _, ext := range []string{"jpg", "png", "mp3", "mp4", "pdf", "docx", "zip"} {
		if _, ok := w.lookup(ext); !ok {
			t.Errorf("default whitelist should include %s", ext)
		}
	}
	if _, ok := w.lookup("exe"); ok {
		t.Error("default whitelist must not include exe")
	}
	if !strings.Contains(w.notAllowedMessage(), "mp4") {
		t.Errorf("notAllowedMessage should list allowed types: %s", w.notAllowedMessage())
	}
}

func TestNewWhitelistNarrow(t *testing.T) {
	w, err := newWhitelist([]string{"jpg", "JPEG", ".mp4", "pdf", "mp4"})
	if err != nil {
		t.Fatalf("narrow whitelist: %v", err)
	}
	want := []string{"jpg", "mp4", "pdf"}
	got := w.allowedExts()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("allowed = %v, want %v", got, want)
	}
	if _, ok := w.lookup("png"); ok {
		t.Error("png should be excluded when configured")
	}
	if _, ok := w.lookup("jpeg"); !ok {
		t.Error("jpeg alias should resolve to jpg")
	}
}

func TestNewWhitelistRejectsUnknown(t *testing.T) {
	if _, err := newWhitelist([]string{"jpg", "exe"}); err == nil {
		t.Fatal("expected error for unsupported extension")
	}
}

func TestValidateDetectedTypes(t *testing.T) {
	w, err := newWhitelist(nil)
	if err != nil {
		t.Fatalf("default whitelist: %v", err)
	}

	webm := append([]byte{0x1a, 0x45, 0xdf, 0xa3, 0x9f, 0x42, 0x86, 0x81, 0x01, 0x42, 0xf7, 0x81, 0x01, 0x42, 0xf2, 0x81, 0x04, 0x42, 0xf3, 0x81, 0x08, 0x42, 0x82, 0x84}, []byte("webm")...)
	ogg := bytes.Repeat([]byte{0}, 48)
	copy(ogg, "OggS\x00")
	copy(ogg[28:], "\x01vorbis")

	docx := testDocx(t)

	cases := []struct {
		name     string
		ext      string
		data     []byte
		wantKind entity.UploadKind
		wantErr  error
	}{
		{name: "png", ext: "png", data: []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), wantKind: entity.KindImage},
		{name: "jpeg alias", ext: "jpeg", data: []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}, wantKind: entity.KindImage},
		{name: "gif", ext: "gif", data: []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00"), wantKind: entity.KindImage},
		{name: "webp", ext: "webp", data: []byte("RIFF\x24\x00\x00\x00WEBPVP8 \x18\x00\x00\x00"), wantKind: entity.KindImage},
		{name: "pdf", ext: "pdf", data: []byte("%PDF-1.7\n1 0 obj\n<<>>\nendobj\n"), wantKind: entity.KindFile},
		{name: "txt", ext: "txt", data: []byte("hello world\n"), wantKind: entity.KindFile},
		{name: "md", ext: "md", data: []byte("# 标题\n\n一段中文正文。\n"), wantKind: entity.KindFile},
		{name: "empty txt", ext: "txt", data: nil, wantKind: entity.KindFile},
		{name: "html disguised as txt", ext: "txt", data: []byte("<!doctype html><html><body>x</body></html>"), wantErr: ErrTypeMismatch},
		{name: "html disguised as md", ext: "md", data: []byte("<!doctype html><html><body>x</body></html>"), wantErr: ErrTypeMismatch},
		{name: "mp3", ext: "mp3", data: []byte("ID3\x04\x00\x00\x00\x00\x00\x00"), wantKind: entity.KindAudio},
		{name: "wav", ext: "wav", data: []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00"), wantKind: entity.KindAudio},
		{name: "ogg", ext: "ogg", data: ogg, wantKind: entity.KindAudio},
		{name: "flac", ext: "flac", data: []byte("fLaC\x00\x00\x00\x22"), wantKind: entity.KindAudio},
		{name: "aac", ext: "aac", data: []byte{0xff, 0xf1, 0x50, 0x80, 0x00, 0x1f, 0xfc}, wantKind: entity.KindAudio},
		{name: "m4a", ext: "m4a", data: []byte("\x00\x00\x00\x18ftypM4A \x00\x00\x00\x00M4A mp42isom"), wantKind: entity.KindAudio},
		{name: "mp4", ext: "mp4", data: []byte("\x00\x00\x00\x18ftypisom\x00\x00\x00\x00isomiso2avc1mp41"), wantKind: entity.KindVideo},
		{name: "webm", ext: "webm", data: webm, wantKind: entity.KindVideo},
		{name: "mov", ext: "mov", data: []byte("\x00\x00\x00\x14ftypqt  \x00\x00\x00\x00qt  \x00\x00"), wantKind: entity.KindVideo},
		{name: "zip", ext: "zip", data: []byte("PK\x03\x04\x14\x00\x00\x00\x08\x00"), wantKind: entity.KindFile},
		{name: "docx", ext: "docx", data: docx, wantKind: entity.KindFile},
		{name: "png disguised as jpg", ext: "jpg", data: []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), wantErr: ErrTypeMismatch},
		{name: "pdf disguised as png", ext: "png", data: []byte("%PDF-1.7\n"), wantErr: ErrTypeMismatch},
		{name: "docx disguised as zip", ext: "zip", data: docx, wantErr: ErrTypeMismatch},
		{name: "exe not allowed", ext: "exe", data: []byte("MZ\x90\x00"), wantErr: ErrTypeNotAllowed},
		{name: "no extension", ext: "", data: []byte("hello"), wantErr: ErrTypeNotAllowed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			detected := mimetype.Detect(tc.data)
			e, err := w.validate(tc.ext, detected, int64(len(tc.data)))
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ext=%q detected=%q err=%v, want %v", tc.ext, detected.String(), err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ext=%q detected=%q unexpected error: %v", tc.ext, detected.String(), err)
			}
			if e.Kind != tc.wantKind {
				t.Fatalf("ext=%q kind=%q, want %q", tc.ext, e.Kind, tc.wantKind)
			}
		})
	}
}

func TestMimeForExt(t *testing.T) {
	cases := map[string]string{
		".jpg":  "image/jpeg",
		"mp3":   "audio/mpeg",
		"m4a":   "audio/mp4",
		".mp4":  "video/mp4",
		".webm": "video/webm",
		".pdf":  "application/pdf",
	}
	for ext, want := range cases {
		got, ok := mimeForExt(ext)
		if !ok || got != want {
			t.Errorf("mimeForExt(%q) = %q, %v; want %q", ext, got, ok, want)
		}
	}
	if _, ok := mimeForExt(".exe"); ok {
		t.Error("exe should not have a mime mapping")
	}
}

func testDocx(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "word/document.xml"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry: %v", err)
		}
		if _, err := w.Write([]byte("<xml/>")); err != nil {
			t.Fatalf("write zip entry: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}
