package guihandler

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"os"
	"sync"

	"github.com/KONshougun/K-game/game/areas"
	"github.com/hajimehoshi/ebiten/v2"
)

// asset è una voce della cache. La decodifica (la parte lenta) può avvenire in
// background, mentre l'immagine di Ebitengine viene creata solo quando serve.
type asset struct {
	once   sync.Once
	pixels *image.RGBA
	opaque bool

	img *ebiten.Image
}

var (
	assetsMutex sync.Mutex
	assets      = map[string]*asset{}
	opaqueImgs  = map[*ebiten.Image]bool{}
)

func getAsset(path string) *asset {
	assetsMutex.Lock()
	defer assetsMutex.Unlock()
	a, ok := assets[path]
	if !ok {
		a = &asset{}
		assets[path] = a
	}
	return a
}

// Legge e decodifica il file: se manca o non è valido, pixels resta nil
func (a *asset) decode(path string) {
	a.once.Do(func() {
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Immagine non valida %s: %v\n", path, err)
			return
		}
		a.pixels = image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
		draw.Draw(a.pixels, a.pixels.Bounds(), img, img.Bounds().Min, draw.Src)
		a.opaque = a.pixels.Opaque()
	})
}

// Preload decodifica le immagini in background, così la prima comparsa a schermo non blocca il gioco
func Preload(paths ...string) {
	for _, path := range paths {
		go getAsset(path).decode(path)
	}
}

// TryLoadImage restituisce false se il file non esiste. Ogni file viene letto una volta sola.
func TryLoadImage(path string) (*ebiten.Image, bool) {
	a := getAsset(path)
	a.decode(path)
	if a.img == nil && a.pixels != nil {
		a.img = ebiten.NewImageFromImage(a.pixels)
		a.pixels = nil
		opaqueImgs[a.img] = a.opaque
	}
	return a.img, a.img != nil
}

// LoadImage non fallisce mai: se il file manca restituisce un segnaposto e lo segnala una volta sola
func LoadImage(path string) *ebiten.Image {
	if img, ok := TryLoadImage(path); ok {
		return img
	}
	fmt.Fprintf(os.Stderr, "Asset mancante, uso un segnaposto: %s\n", path)
	a := getAsset(path)
	a.img = newPlaceholder(path)
	opaqueImgs[a.img] = true
	return a.img
}

// IsOpaque indica se l'immagine non ha trasparenze (es. ritratti con lo sfondo)
func IsOpaque(img *ebiten.Image) bool {
	return opaqueImgs[img]
}

// Segnaposto: riquadro con una tinta ricavata dal percorso, per distinguere gli asset mancanti
func newPlaceholder(path string) *ebiten.Image {
	h := fnv.New32a()
	h.Write([]byte(path))
	v := h.Sum32()
	base := color.RGBA{uint8(50 + v%70), uint8(40 + (v>>8)%60), uint8(50 + (v>>16)%80), 255}

	const size = 96
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			c := base
			if x < 3 || y < 3 || x >= size-3 || y >= size-3 || abs(x-y) < 2 || abs(x+y-size) < 2 {
				c = color.RGBA{base.R + 50, base.G + 50, base.B + 50, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return ebiten.NewImageFromImage(img)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// GetCombatBackground restituisce lo sfondo della zona. Se l'immagine non è ancora stata
// disegnata, ne genera uno con i colori della zona.
func GetCombatBackground(area areas.AreaId) *ebiten.Image {
	path := AreaBackgroundPath(area)
	if img, ok := TryLoadImage(path); ok {
		return img
	}
	a := getAsset(path)
	a.img = newAreaPlaceholder(GetAreaInfo(area))
	return a.img
}

func AreaBackgroundPath(area areas.AreaId) string {
	return fmt.Sprintf("asset/background/area/%s.png", GetAreaInfo(area).Asset)
}

func newAreaPlaceholder(info AreaInfo) *ebiten.Image {
	const w, h, horizon = 320, 180, 80
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		c := lerpRGB(info.Sky, info.Ground, 0.25*float64(y)/horizon)
		if y >= horizon {
			c = lerpRGB(info.Ground, color.NRGBA{0, 0, 0, 255}, 0.55*float64(y-horizon)/(h-horizon))
		}
		for x := range w {
			img.Set(x, y, c)
		}
	}
	return ebiten.NewImageFromImage(img)
}

func lerpRGB(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.NRGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 255}
}
