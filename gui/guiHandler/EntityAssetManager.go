package guihandler

import (
	"fmt"
	"image"
	"strings"

	"github.com/KONshougun/K-game/model/entity"
	"github.com/hajimehoshi/ebiten/v2"
)

// AnimationKind è il suffisso del file con i fotogrammi dell'animazione
type AnimationKind string

const (
	IdleAnimation    AnimationKind = "Idle"
	AttackAnimation  AnimationKind = "Attack"
	DefenseAnimation AnimationKind = "Defense"
	DeathAnimation   AnimationKind = "Death"
)

// Tutti gli spritesheet usano la stessa griglia
const (
	SheetColumns = 4
	SheetRows    = 2
)

type SpriteSheet struct {
	Frames []*ebiten.Image
}

var sheets = map[string]*SpriteSheet{}

func entityPath(name string, entityT entity.EntityType, suffix string) string {
	name = strings.ReplaceAll(name, " ", "_")
	return fmt.Sprintf("asset/entity/%s/%s/%s_%s.png", entityT.String(), name, name, suffix)
}

func GetAvatar(name string, entityT entity.EntityType) *ebiten.Image {
	return LoadImage(entityPath(name, entityT, "Avatar"))
}
func GetIcon(name string, entityT entity.EntityType) *ebiten.Image {
	return LoadImage(entityPath(name, entityT, "Icon"))
}
func GetAbilities(name string, entityT entity.EntityType, l int) []*ebiten.Image {
	abilities := make([]*ebiten.Image, l)
	for i := range l {
		abilities[i] = LoadImage(entityPath(name, entityT, fmt.Sprintf("Ability_%v", i+1)))
	}
	return abilities
}

// GetAnimation restituisce nil se l'entità non ha ancora quello spritesheet
func GetAnimation(name string, entityT entity.EntityType, kind AnimationKind) *SpriteSheet {
	path := entityPath(name, entityT, string(kind))
	if sheet, ok := sheets[path]; ok {
		return sheet
	}
	var sheet *SpriteSheet
	if img, ok := TryLoadImage(path); ok {
		w, h := img.Bounds().Dx()/SheetColumns, img.Bounds().Dy()/SheetRows
		sheet = &SpriteSheet{}
		for i := range SheetColumns * SheetRows {
			x, y := i%SheetColumns*w, i/SheetColumns*h
			sheet.Frames = append(sheet.Frames, img.SubImage(image.Rect(x, y, x+w, y+h)).(*ebiten.Image))
		}
	}
	sheets[path] = sheet
	return sheet
}

// PreloadEntity prepara in background tutte le immagini di un'entità
func PreloadEntity(name string, entityT entity.EntityType) {
	for _, suffix := range []string{"Avatar", "Icon", string(IdleAnimation), string(AttackAnimation),
		string(DefenseAnimation), string(DeathAnimation)} {
		Preload(entityPath(name, entityT, suffix))
	}
}
