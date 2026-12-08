package rich

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/workspace"
	_ "golang.org/x/image/webp"
)

const (
	MaxAttachment = 16 << 20
	MaxTotal      = 32 << 20
	MaxPixels     = 24_000_000
)

func ReadAttachment(path string) (workspace.Attachment, error) {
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
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err == nil {
		if !imageSizeOK(cfg) {
			return workspace.Attachment{}, errors.New("attachment image is too large")
		}
		out.MIME = "image/" + format
		return out, nil
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return workspace.Attachment{}, errors.New("attachment must be UTF-8 text or an image")
	}
	return out, nil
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
