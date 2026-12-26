package pdf

import (
	"errors"
	"fmt"
	"html"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/klippa-app/go-pdfium/requests"
)

// 216 dots per inch are three pixels for each point. That is sharp at the usual text size on a Retina screen.
const (
	pictureDPI   = 216
	pictureScale = pictureDPI / 72
	// A larger page would need a very large image.
	maxPictureSide = 4096
)

// picture is a part of a page that stays an image.
type picture struct {
	name string
	// width, height and drop are in points. drop is the part below the baseline.
	width, height, drop float64
	// drawing is true for lines and text on white. They are stored without the white, so they fit every theme.
	drawing bool
}

// pictures saves parts of pages. It keeps the image of one page.
type pictures struct {
	file    *File
	dir     string
	count   int
	symbols map[string]*picture

	number int
	scale  float64
	page   image.Image
	free   func()
}

func (s *pictures) load(p *page) error {
	if s.number == p.number {
		return nil
	}
	s.release()
	s.scale = min(pictureScale, maxPictureSide/max(p.box.width(), p.box.height()))
	drawn, err := s.file.pdfium.RenderPageInDPI(&requests.RenderPageInDPI{
		DPI:  max(1, int(s.scale*72)),
		Page: requests.Page{ByIndex: &requests.PageByIndex{Document: s.file.document, Index: p.number - 1}},
	})
	if err != nil {
		return fmt.Errorf("draw page %d: %w", p.number, err)
	}
	s.number, s.page, s.free = p.number, drawn.Result.RenderedImage, drawn.Cleanup
	return nil
}

func (s *pictures) release() {
	if s.free != nil {
		s.free()
	}
	s.number, s.page, s.free = 0, nil, nil
}

// cut returns a part of the page, inside its edges.
func (s *pictures) cut(p *page, region rect) (*image.NRGBA, error) {
	if err := s.load(p); err != nil {
		return nil, err
	}
	at := func(points float64) int { return int(points * s.scale) }
	area := image.Rect(at(region.x0), at(region.y0), at(region.x1)+1, at(region.y1)+1).Intersect(s.page.Bounds())
	if area.Empty() {
		return nil, nil
	}
	part := image.NewNRGBA(image.Rect(0, 0, area.Dx(), area.Dy()))
	draw.Draw(part, part.Bounds(), s.page, area.Min, draw.Src)
	return part, nil
}

// save stores a part of the page. It returns nothing when the part is outside the page.
func (s *pictures) save(p *page, region rect) (*picture, error) {
	part, err := s.cut(p, region)
	if err != nil || part == nil {
		return nil, err
	}
	return s.store(part, region)
}

func (s *pictures) store(part *image.NRGBA, region rect) (saved *picture, err error) {
	drawing := isDrawing(part)
	if drawing {
		removeWhite(part)
	}
	s.count++
	saved = &picture{name: fmt.Sprintf("%04d.png", s.count), width: region.width(), height: region.height(), drawing: drawing}
	file, err := os.OpenFile(filepath.Join(s.dir, saved.name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create picture: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if err := png.Encode(file, part); err != nil {
		return nil, fmt.Errorf("save picture: %w", err)
	}
	return saved, nil
}

// saveSymbol stores the picture of a character that the file does not name. Equal symbols share one picture.
func (s *pictures) saveSymbol(p *page, g glyph) (*picture, error) {
	region := g.box.grow(0.3)
	part, err := s.cut(p, region)
	if err != nil || part == nil {
		return nil, err
	}
	key := fmt.Sprintf("%s|%s|%.1f|%.1f|%s", g.font.name, g.text, region.width(), region.height(), shapeOf(part))
	if s.symbols[key] == nil {
		if s.symbols[key], err = s.store(part, region); err != nil {
			return nil, err
		}
	}
	symbol := *s.symbols[key]
	symbol.drop = region.y1 - g.baseline
	return &symbol, nil
}

// shapeOf tells apart symbols of the same size. Two pictures of one symbol can still differ, which only costs space.
func shapeOf(part *image.NRGBA) string {
	const cells = 4
	var shape strings.Builder
	size := part.Bounds().Size()
	for row := range cells {
		for column := range cells {
			ink, count := 0, 0
			for y := row * size.Y / cells; y < (row+1)*size.Y/cells; y++ {
				for x := column * size.X / cells; x < (column+1)*size.X/cells; x++ {
					ink += 255 - int(part.NRGBAAt(x, y).G)
					count++
				}
			}
			fmt.Fprint(&shape, ink/max(count, 1)/64)
		}
	}
	return shape.String()
}

// isDrawing is true for few colours inside a white edge. A photo has many colours.
func isDrawing(part *image.NRGBA) bool {
	const mostColours = 60
	size := part.Bounds().Size()
	// Three bits of each channel are enough to tell a photo from a drawing.
	var colours [512]int
	for i := 0; i < len(part.Pix); i += 4 {
		red, green, blue := part.Pix[i], part.Pix[i+1], part.Pix[i+2]
		colours[int(red>>5)<<6|int(green>>5)<<3|int(blue>>5)]++
	}
	common := 0
	for _, count := range colours {
		if count*2000 > size.X*size.Y {
			common++
		}
	}
	return common <= mostColours && hasWhiteEdge(part)
}

func hasWhiteEdge(part *image.NRGBA) bool {
	const share = 0.9
	size := part.Bounds().Size()
	white := 0
	check := func(x, y int) {
		if c := part.NRGBAAt(x, y); min(c.R, c.G, c.B) > 245 {
			white++
		}
	}
	for x := range size.X {
		check(x, 0)
		check(x, size.Y-1)
	}
	for y := range size.Y {
		check(0, y)
		check(size.X-1, y)
	}
	return float64(white) >= share*float64(2*(size.X+size.Y))
}

// removeWhite makes a picture that looks the same as before on white paper.
func removeWhite(part *image.NRGBA) {
	for i := 0; i < len(part.Pix); i += 4 {
		pixel := part.Pix[i : i+4]
		alpha := 255 - int(min(pixel[0], pixel[1], pixel[2]))
		for channel := range 3 {
			if alpha > 0 {
				pixel[channel] = uint8(max(0, 255-(255-int(pixel[channel]))*255/alpha))
			}
		}
		pixel[3] = uint8(alpha)
	}
}

// html shows the picture at the size that it has in print, compared to the text around it.
func (p *picture) html(description string, textSize float64) string {
	class := ""
	if p.drawing {
		class = `class="drawing" `
	}
	return fmt.Sprintf(`<img %ssrc="images/%s" alt="%s" style="width:%.2fem"/>`, class, p.name, html.EscapeString(description), p.width/textSize)
}

// inlineHTML puts the picture on the baseline of a sentence.
func (p *picture) inlineHTML(textSize float64) string {
	return fmt.Sprintf(`<img class="drawing symbol" src="images/%s" alt="symbol" style="width:%.2fem;vertical-align:%.2fem"/>`,
		p.name, p.width/textSize, -p.drop/textSize)
}
