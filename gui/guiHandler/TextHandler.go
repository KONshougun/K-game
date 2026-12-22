package guihandler

import (
	"bytes"
	"image/color"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/text/language"
)

type TextSize byte

const (
	VerySmallSize TextSize = 8
	SmallSize     TextSize = 12
	NormalSize    TextSize = 16
	MediumSize    TextSize = 20
	LargeSize     TextSize = 24
	VeryLargeSize TextSize = 32
)

type TextLineSpacing byte

const (
	NoneSpace      TextLineSpacing = 0
	SmallSpace     TextLineSpacing = 8
	NormalSpace    TextLineSpacing = 16
	LargeSpace     TextLineSpacing = 24
	VeryLargeSpace TextLineSpacing = 32
)

// FONT
type Font string

const (
	NotoSerif = "asset/ui/font/NotoSerif.ttf"
)

type faceKey struct {
	font Font
	size float64
}

var (
	fontSources = map[Font]*text.GoTextFaceSource{}
	fontFaces   = map[faceKey]*text.GoTextFace{}
)

// LoadFont legge il file del font una sola volta e riusa le Face già create
func LoadFont(font Font, size float64) text.Face {
	key := faceKey{font, size}
	if face, ok := fontFaces[key]; ok {
		return face
	}

	source, ok := fontSources[font]
	if !ok {
		data, err := os.ReadFile(string(font))
		if err != nil {
			panic(err)
		}
		source, err = text.NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		fontSources[font] = source
	}

	face := &text.GoTextFace{
		Source:   source,
		Language: language.Italian,
		Size:     size,
	}
	fontFaces[key] = face
	return face
}

type Text struct {
	Content string
	Face    text.Face
	Layout  *text.DrawOptions
}

func NewText(str string, c color.Color, size TextSize, space TextLineSpacing, horizontalAlign, verticalAlign text.Align) Text {
	return Text{
		Content: str,
		Face:    LoadFont(NotoSerif, float64(size)),
		Layout: &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{
				LineSpacing:    float64(space),
				PrimaryAlign:   horizontalAlign,
				SecondaryAlign: verticalAlign,
			},
			DrawImageOptions: ebiten.DrawImageOptions{
				ColorScale: colorScale(c),
			},
		},
	}
}
func colorScale(c color.Color) ebiten.ColorScale {
	var scale ebiten.ColorScale
	scale.ScaleWithColor(c)
	return scale
}

func (t Text) Fit(area Area) bool {
	return t.FitString(t.Content, area)
}

// FitString controlla se str entrerebbe nell'area con lo stile di t
func (t Text) FitString(str string, area Area) bool {
	w, h := text.Measure(str, t.Face, t.Layout.LineSpacing)
	return w <= area.Width && h <= area.Height
}

var textOpts text.DrawOptions

// DrawText disegna testo semplice: x e y sono il punto di ancoraggio secondo gli allineamenti
func DrawText(screen *ebiten.Image, str string, size TextSize, c color.Color, x, y float64, horizontalAlign, verticalAlign text.Align) {
	textOpts = text.DrawOptions{}
	textOpts.GeoM.Translate(math.Round(x), math.Round(y))
	textOpts.ColorScale.ScaleWithColor(c)
	textOpts.LineSpacing = float64(size) * 1.4
	textOpts.PrimaryAlign = horizontalAlign
	textOpts.SecondaryAlign = verticalAlign
	text.Draw(screen, str, LoadFont(NotoSerif, float64(size)), &textOpts)
}

// WrapText va a capo tra le parole per restare entro width
func WrapText(str string, size TextSize, width float64) string {
	face := LoadFont(NotoSerif, float64(size))
	var out strings.Builder
	for i, paragraph := range strings.Split(str, "\n") {
		if i > 0 {
			out.WriteByte('\n')
		}
		line := ""
		for _, word := range strings.Fields(paragraph) {
			switch {
			case line == "":
				line = word
			case text.Advance(line+" "+word, face) <= width:
				line += " " + word
			default:
				out.WriteString(line)
				out.WriteByte('\n')
				line = word
			}
		}
		out.WriteString(line)
	}
	return out.String()
}

func TextWidth(str string, size TextSize) float64 {
	return text.Advance(str, LoadFont(NotoSerif, float64(size)))
}

// FormatNumber scrive un valore del backend come intero, senza mostrare numeri assurdi per Inf e NaN
func FormatNumber(v float64) string {
	switch {
	case math.IsNaN(v):
		return "?"
	case math.IsInf(v, 0):
		return "∞"
	}
	return strconv.Itoa(int(v))
}
