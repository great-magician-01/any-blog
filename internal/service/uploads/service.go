// Package uploads 实现附件白名单校验、落盘、受保护访问定位与孤立附件清理。
package uploads

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/great-magician-01/any-blog/internal/entity"
)

// Input 是一次待保存的上传文件；Open 每次调用都返回新的读取流。
type Input struct {
	Name string
	Size int64
	Open func() (io.ReadCloser, error)
}

// File 是受保护附件访问的定位结果。
type File struct {
	Path           string
	MimeType       string
	AttachmentName string // 非空时以 attachment 下载
}

// Service 负责上传校验、落盘与附件访问定位。
type Service struct {
	store UploadStore
	dir   string
	wl    *whitelist
}

// New 按白名单配置构造上传服务；allowedExts 为空时使用内置完整白名单。
func New(store UploadStore, uploadDir string, allowedExts []string) (*Service, error) {
	wl, err := newWhitelist(allowedExts)
	if err != nil {
		return nil, err
	}
	return &Service{store: store, dir: uploadDir, wl: wl}, nil
}

// MaxBodySize 返回单次上传请求体允许的最大字节数（最大类型上限 + multipart 余量）。
func (s *Service) MaxBodySize() int64 { return s.wl.maxBodySize() }

// Upload 按白名单校验真实内容后落到本地卷并记录路径。
func (s *Service) Upload(ctx context.Context, in Input) (*entity.Upload, error) {
	ext := extFromFilename(in.Name)
	e, ok := s.wl.lookup(ext)
	if !ok {
		return nil, entity.UnsupportedMedia("unsupported_type", s.wl.notAllowedMessage())
	}
	if in.Size > e.MaxSize {
		return nil, entity.PayloadTooLarge(e.tooLargeMessage())
	}

	detected, err := detectMIME(in)
	if err != nil {
		return nil, entity.BadRequest("invalid_file", "读取文件失败")
	}
	if _, err := s.wl.validate(ext, detected, in.Size); err != nil {
		if errors.Is(err, ErrTypeMismatch) {
			return nil, entity.UnsupportedMedia("type_mismatch", "文件内容与扩展名不符，请确认上传的是真实的 ."+ext+" 文件")
		}
		return nil, entity.UnsupportedMedia("unsupported_type", s.wl.notAllowedMessage())
	}

	now := time.Now()
	sub := filepath.Join(now.Format("2006"), now.Format("01"))
	if err := os.MkdirAll(filepath.Join(s.dir, sub), 0o755); err != nil {
		return nil, fmt.Errorf("创建上传目录: %w", err)
	}

	name := randHex(8) + "." + ext
	target := filepath.Join(s.dir, sub, name)
	if err := saveFile(target, in); err != nil {
		return nil, fmt.Errorf("保存上传文件: %w", err)
	}

	url := "/uploads/" + now.Format("2006") + "/" + now.Format("01") + "/" + name
	if err := s.store.CreateUpload(ctx, url, e.Mime, in.Size); err != nil {
		_ = os.Remove(target)
		return nil, err
	}
	return &entity.Upload{
		URL:  url,
		Mime: e.Mime,
		Kind: e.Kind,
		Name: originalName(in.Name),
		Size: in.Size,
	}, nil
}

// Locate 把 /uploads/* 相对路径解析为上传目录内的真实文件与响应元数据。
func (s *Service) Locate(rel string) (File, bool) {
	rel = strings.TrimPrefix(path.Clean("/"+rel), "/")
	if rel == "" || strings.Contains(rel, "..") {
		return File{}, false
	}
	full := filepath.Join(s.dir, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return File{}, false
	}
	f := File{Path: full}
	ext := filepath.Ext(rel)
	if mimeType, ok := mimeForExt(ext); ok {
		f.MimeType = mimeType
	}
	if kind, ok := kindForExt(ext); ok && kind == entity.KindFile {
		f.AttachmentName = path.Base(rel)
	}
	return f, true
}

func detectMIME(in Input) (*mimetype.MIME, error) {
	f, err := in.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return mimetype.DetectReader(f)
}

func saveFile(target string, in Input) error {
	src, err := in.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(target)
		return err
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(target)
		return err
	}
	return nil
}

func originalName(raw string) string {
	name := path.Base(strings.ReplaceAll(raw, "\\", "/"))
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == "/" {
		return "附件"
	}
	runes := []rune(name)
	if len(runes) > 160 {
		name = string(runes[:160])
	}
	return name
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("150405.000000")
	}
	return hex.EncodeToString(b)
}
