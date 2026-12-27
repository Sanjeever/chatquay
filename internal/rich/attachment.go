package rich

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/workspace"
	_ "golang.org/x/image/webp"
)

const (
	MaxAttachment = 16 << 20
	MaxTotal      = 32 << 20
	MaxPixels     = 24_000_000
)

func ReadAttachment(ctx context.Context, path string) (workspace.Attachment, error) {
	var out workspace.Attachment
	f, err := os.Open(path)
	if err != nil {
		return out, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return out, err
	}
	if !info.Mode().IsRegular() {
		return out, errors.New("attachment must be a regular file")
	}
	raw, err := io.ReadAll(io.LimitReader(f, MaxAttachment+1))
	if err != nil {
		return out, err
	}
	if len(raw) > MaxAttachment {
		return out, errors.New("attachment exceeds 16 MiB")
	}
	out = workspace.Attachment{Name: filepath.Base(path), Data: raw, MIME: "text/plain"}
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".docx", ".pptx", ".xlsx":
		out.Data, err = officeText(ctx, raw, ext)
		return out, err
	case ".pdf":
		out.Data, err = readPDF(ctx, raw)
		return out, err
	}
	if mime, err := imageMIME(raw); err == nil {
		out.MIME = mime
		return out, nil
	} else if mime != "" {
		return workspace.Attachment{}, err
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return workspace.Attachment{}, errors.New("attachment must be UTF-8 text or an image")
	}
	return out, nil
}

func PastedImage(raw []byte) (workspace.Attachment, error) {
	if len(raw) > MaxAttachment {
		return workspace.Attachment{}, errors.New("attachment exceeds 16 MiB")
	}
	mime, err := imageMIME(raw)
	if err != nil {
		return workspace.Attachment{}, err
	}
	format := mime[len("image/"):]
	return workspace.Attachment{Name: "clipboard." + format, MIME: mime, Data: raw}, nil
}

func imageMIME(raw []byte) (string, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	mime := "image/" + format
	if !imageSizeOK(cfg) {
		return mime, errors.New("attachment image is too large")
	}
	return mime, nil
}

func DecodeImage(raw []byte) (image.Image, error) {
	if len(raw) > MaxAttachment {
		return nil, errors.New("attachment exceeds 16 MiB")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if !imageSizeOK(cfg) {
		return nil, errors.New("attachment image is too large")
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	return img, err
}

func imageSizeOK(cfg image.Config) bool {
	return cfg.Width > 0 && cfg.Height > 0 && cfg.Width <= MaxPixels/cfg.Height
}
