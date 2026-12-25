package pdf

import (
	"bytes"
	"fmt"
	"image/png"

	"github.com/klippa-app/go-pdfium/requests"
)

const (
	maxImageWidth  = 4096
	maxImageHeight = 8192
)

// DrawPage returns a PNG image of a page. Pages start at 1, and width is in pixels.
func (f *File) DrawPage(number, width int) ([]byte, error) {
	drawn, err := f.pdfium.RenderPageInPixels(&requests.RenderPageInPixels{
		Page:   requests.Page{ByIndex: &requests.PageByIndex{Document: f.document, Index: number - 1}},
		Width:  min(max(width, 1), maxImageWidth),
		Height: maxImageHeight,
	})
	if err != nil {
		return nil, fmt.Errorf("draw page %d: %w", number, err)
	}
	defer drawn.Cleanup()

	var image bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&image, drawn.Result.RenderedImage); err != nil {
		return nil, fmt.Errorf("encode page %d: %w", number, err)
	}
	return image.Bytes(), nil
}
