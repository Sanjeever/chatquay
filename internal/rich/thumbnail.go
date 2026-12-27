package rich

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
	"golang.org/x/image/draw"
)

func GalleryImage(raw []byte) (workspace.Attachment, []byte, error) {
	file, err := PastedImage(raw)
	if err != nil || file.MIME == "image/gif" {
		return workspace.Attachment{}, nil, errors.New("unsupported image response")
	}
	file.Name = "image." + strings.TrimPrefix(file.MIME, "image/")
	img, err := DecodeImage(raw)
	if err != nil {
		return workspace.Attachment{}, nil, err
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	long := max(160, w, h)
	thumb := image.NewRGBA(image.Rect(0, 0, max(1, w*160/long), max(1, h*160/long)))
	draw.ApproxBiLinear.Scale(thumb, thumb.Bounds(), img, img.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	err = png.Encode(&buf, thumb)
	return file, buf.Bytes(), err
}
