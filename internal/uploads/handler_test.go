package uploads

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakeDB struct {
	args []any
	err  error
}

func (f *fakeDB) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	f.args = args
	return pgconn.CommandTag{}, f.err
}

func newTestServer(t *testing.T, dir string, db execer, allowed []string) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{UploadDir: dir}
	h, err := newHandler(cfg, db, allowed)
	if err != nil {
		t.Fatalf("new handler: %v", err)
	}
	r := gin.New()
	r.POST("/api/uploads", h.Upload)
	r.GET("/uploads/*filepath", h.Serve)
	return r
}

func doUpload(t *testing.T, r http.Handler, filename string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/uploads", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v (%s)", err, rec.Body.String())
	}
	return body
}

func TestUploadAcceptsWhitelistedAttachments(t *testing.T) {
	mp3 := append([]byte("ID3\x04\x00\x00\x00\x00\x00\x00"), bytes.Repeat([]byte{0x55}, 512)...)
	files := []struct {
		filename string
		content  []byte
		kind     string
		mime     string
		suffix   string
	}{
		{"song.mp3", mp3, "audio", "audio/mpeg", ".mp3"},
		{"clip.mp4", []byte("\x00\x00\x00\x18ftypisom\x00\x00\x00\x00isomiso2avc1mp41"), "video", "video/mp4", ".mp4"},
		{"doc.pdf", []byte("%PDF-1.7\n1 0 obj\n"), "file", "application/pdf", ".pdf"},
		{"photo.PNG", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), "image", "image/png", ".png"},
		{"report.docx", testDocx(t), "file", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", ".docx"},
	}
	for _, tc := range files {
		t.Run(tc.filename, func(t *testing.T) {
			dir := t.TempDir()
			db := &fakeDB{}
			r := newTestServer(t, dir, db, nil)
			rec := doUpload(t, r, tc.filename, tc.content)
			if rec.Code != http.StatusCreated {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			body := decodeBody(t, rec)
			if body["kind"] != tc.kind || body["mime"] != tc.mime {
				t.Fatalf("kind/mime = %v/%v, want %s/%s", body["kind"], body["mime"], tc.kind, tc.mime)
			}
			url, _ := body["url"].(string)
			if !strings.HasPrefix(url, "/uploads/") || !strings.HasSuffix(url, tc.suffix) {
				t.Fatalf("unexpected url: %q", url)
			}
			if body["size"] != float64(len(tc.content)) {
				t.Fatalf("size = %v, want %d", body["size"], len(tc.content))
			}
			rel := strings.TrimPrefix(url, "/uploads/")
			saved, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
			if err != nil {
				t.Fatalf("saved file missing: %v", err)
			}
			if !bytes.Equal(saved, tc.content) {
				t.Fatal("saved content does not match upload")
			}
			if len(db.args) != 3 || db.args[0] != url || db.args[1] != tc.mime || db.args[2] != int64(len(tc.content)) {
				t.Fatalf("db args = %#v", db.args)
			}
		})
	}
}

func TestUploadRejectsDisallowedAndMismatchedFiles(t *testing.T) {
	cases := []struct {
		name     string
		filename string
		content  []byte
		wantCode int
		wantMsg  string
	}{
		{"exe not in whitelist", "tool.exe", []byte("MZ\x90\x00\x03"), http.StatusUnsupportedMediaType, "只能上传"},
		{"html not in whitelist", "page.html", []byte("<html></html>"), http.StatusUnsupportedMediaType, "只能上传"},
		{"png disguised as jpg", "fake.jpg", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), http.StatusUnsupportedMediaType, "扩展名不符"},
		{"pdf disguised as mp3", "fake.mp3", []byte("%PDF-1.7\n"), http.StatusUnsupportedMediaType, "扩展名不符"},
		{"docx disguised as zip", "fake.zip", testDocx(t), http.StatusUnsupportedMediaType, "扩展名不符"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			db := &fakeDB{}
			r := newTestServer(t, dir, db, nil)
			rec := doUpload(t, r, tc.filename, tc.content)
			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tc.wantCode, rec.Body.String())
			}
			if msg, _ := decodeBody(t, rec)["error"].(string); !strings.Contains(msg, tc.wantMsg) {
				t.Fatalf("error = %q, want contains %q", msg, tc.wantMsg)
			}
			if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
				t.Fatalf("rejected upload must not leave files: %v", entries)
			}
			if len(db.args) != 0 {
				t.Fatalf("rejected upload must not touch db: %v", db.args)
			}
		})
	}
}

func TestUploadRespectsConfiguredWhitelist(t *testing.T) {
	dir := t.TempDir()
	r := newTestServer(t, dir, &fakeDB{}, []string{"png"})
	mp3 := append([]byte("ID3\x04\x00\x00\x00\x00\x00\x00"), bytes.Repeat([]byte{0x55}, 128)...)
	if rec := doUpload(t, r, "song.mp3", mp3); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("mp3 should be rejected when whitelist is png only: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doUpload(t, r, "photo.png", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")); rec.Code != http.StatusCreated {
		t.Fatalf("png should be accepted: %d %s", rec.Code, rec.Body.String())
	}
}

func TestUploadSizeLimits(t *testing.T) {
	t.Run("per kind limit", func(t *testing.T) {
		r := newTestServer(t, t.TempDir(), &fakeDB{}, nil)
		big := bytes.Repeat([]byte{0xAA}, 10<<20+1)
		rec := doUpload(t, r, "big.png", big)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if msg, _ := decodeBody(t, rec)["error"].(string); !strings.Contains(msg, "图片不能超过 10MB") {
			t.Fatalf("error = %q", msg)
		}
	})
	t.Run("request body limit", func(t *testing.T) {
		r := newTestServer(t, t.TempDir(), &fakeDB{}, []string{"png"})
		big := bytes.Repeat([]byte{0xAA}, 12<<20)
		rec := doUpload(t, r, "big.png", big)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("missing file", func(t *testing.T) {
		r := newTestServer(t, t.TempDir(), &fakeDB{}, nil)
		req := httptest.NewRequest(http.MethodPost, "/api/uploads", strings.NewReader(""))
		req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})
}

func TestUploadRemovesFileWhenDBFails(t *testing.T) {
	dir := t.TempDir()
	r := newTestServer(t, dir, &fakeDB{err: errors.New("db down")}, nil)
	mp3 := append([]byte("ID3\x04\x00\x00\x00\x00\x00\x00"), bytes.Repeat([]byte{0x55}, 128)...)
	rec := doUpload(t, r, "song.mp3", mp3)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var found []string
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			found = append(found, path)
		}
		return nil
	})
	if len(found) != 0 {
		t.Fatalf("file should be removed after db failure: %v", found)
	}
}

func TestServeRangeAndContentType(t *testing.T) {
	dir := t.TempDir()
	r := newTestServer(t, dir, &fakeDB{}, nil)
	mp3 := append([]byte("ID3\x04\x00\x00\x00\x00\x00\x00"), bytes.Repeat([]byte{0x55}, 1000)...)
	rec := doUpload(t, r, "song.mp3", mp3)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload failed: %d %s", rec.Code, rec.Body.String())
	}
	url := decodeBody(t, rec)["url"].(string)

	req := httptest.NewRequest(http.MethodGet, url, nil)
	full := httptest.NewRecorder()
	r.ServeHTTP(full, req)
	if full.Code != http.StatusOK {
		t.Fatalf("serve status = %d", full.Code)
	}
	if ct := full.Header().Get("Content-Type"); ct != "audio/mpeg" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if full.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff: %v", full.Header())
	}
	if !bytes.Equal(full.Body.Bytes(), mp3) {
		t.Fatal("served body mismatch")
	}

	rangeReq := httptest.NewRequest(http.MethodGet, url, nil)
	rangeReq.Header.Set("Range", "bytes=0-9")
	partial := httptest.NewRecorder()
	r.ServeHTTP(partial, rangeReq)
	if partial.Code != http.StatusPartialContent {
		t.Fatalf("range status = %d, body = %s", partial.Code, partial.Body.String())
	}
	if !strings.HasPrefix(partial.Header().Get("Content-Range"), "bytes 0-9/") {
		t.Fatalf("Content-Range = %q", partial.Header().Get("Content-Range"))
	}
	if !bytes.Equal(partial.Body.Bytes(), mp3[:10]) {
		t.Fatal("range body mismatch")
	}

	missing := httptest.NewRecorder()
	r.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/uploads/2026/12/missing.mp3", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d", missing.Code)
	}
}

func TestServeUsesRegistryMimeEvenWhenWhitelistNarrowed(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "2025", "01")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "old.mp4"), []byte("\x00\x00\x00\x18ftypisom"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := newTestServer(t, dir, &fakeDB{}, []string{"png"})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/uploads/2025/01/old.mp4", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "video/mp4" {
		t.Fatalf("Content-Type = %q, want video/mp4", ct)
	}
}

func TestServeHardensHeadersAndAttachments(t *testing.T) {
	dir := t.TempDir()
	r := newTestServer(t, dir, &fakeDB{}, nil)

	pdf := []byte("%PDF-1.7\n1 0 obj\n")
	rec := doUpload(t, r, "doc.pdf", pdf)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload pdf failed: %d %s", rec.Code, rec.Body.String())
	}
	url := decodeBody(t, rec)["url"].(string)
	served := httptest.NewRecorder()
	r.ServeHTTP(served, httptest.NewRequest(http.MethodGet, url, nil))
	if served.Code != http.StatusOK {
		t.Fatalf("serve pdf status = %d", served.Code)
	}
	if cd := served.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") {
		t.Fatalf("document should download as attachment, Content-Disposition = %q", cd)
	}
	if csp := served.Header().Get("Content-Security-Policy"); csp != "default-src 'none'; sandbox" {
		t.Fatalf("upload CSP = %q", csp)
	}
	if served.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff: %v", served.Header())
	}

	mp3 := append([]byte("ID3\x04\x00\x00\x00\x00\x00\x00"), bytes.Repeat([]byte{0x55}, 64)...)
	rec = doUpload(t, r, "song.mp3", mp3)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload mp3 failed: %d %s", rec.Code, rec.Body.String())
	}
	mp3URL := decodeBody(t, rec)["url"].(string)
	served = httptest.NewRecorder()
	r.ServeHTTP(served, httptest.NewRequest(http.MethodGet, mp3URL, nil))
	if cd := served.Header().Get("Content-Disposition"); cd != "" {
		t.Fatalf("media should stay inline, Content-Disposition = %q", cd)
	}
}
