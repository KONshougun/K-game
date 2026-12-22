package guihandler

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"github.com/KONshougun/K-game/game/armors"
	"github.com/KONshougun/K-game/model"
	"github.com/KONshougun/K-game/model/equipment/armor"
	"github.com/KONshougun/K-game/model/equipment/weapon"
	"github.com/KONshougun/K-game/model/stat"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Percorsi delle icone di oggetti ed equipaggiamento (vedi asset/README.md)

var itemAssets = [model.ItemCount]string{
	model.Gold:               "Gold",
	model.PellicciaLupo:      "PellicciaLupo",
	model.Scaglie:            "Scaglie",
	model.Ossa:               "Ossa",
	model.PozioniCuraPiccole: "PozioniCuraPiccole",
	model.PozioniCuraMedie:   "PozioniCuraMedie",
	model.PozioniCureGrandi:  "PozioniCuraGrandi",
	model.PozioniXp:          "PozioniXp",
}

func ItemIconPath(i model.Item) string {
	return "asset/item/" + itemAssets[i] + ".png"
}

func UniqueItemIconPath(i model.UniqueItem) string {
	return "asset/item/unique/" + fileName(i.String()) + ".png"
}

func WeaponIconPath(t weapon.WeaponType, set weapon.WeaponSet) string {
	return "asset/equipment/weapon/" + t.String() + "/" + fileName(set.String()) + ".png"
}

func ArmorIconPath(p armor.ArmorPieceType, set armor.ArmorSet) string {
	return "asset/equipment/armor/" + fileName(set.String()) + "/" + p.String() + ".png"
}

func fileName(s string) string {
	return strings.ReplaceAll(s, " ", "_")
}

// DrawIcon disegna l'icona o, se il file non c'è ancora, una casella con le iniziali
func DrawIcon(screen *ebiten.Image, path, name string, a Area, alpha float64) {
	FillArea(screen, a, WithAlpha(SlotColor, alpha))
	if img, ok := TryLoadImage(path); ok {
		DrawImageCover(screen, img, a.Inset(2), Tint(1, alpha))
	} else {
		size := NormalSize
		if a.Height >= 56 {
			size = LargeSize
		}
		DrawText(screen, initials(name), size, WithAlpha(Muted, alpha), a.CenterX(), a.CenterY(), text.AlignCenter, text.AlignCenter)
	}
	StrokeArea(screen, a, 1, WithAlpha(color.NRGBA{Gold.R, Gold.G, Gold.B, 140}, alpha))
}

func initials(name string) string {
	str := ""
	for _, word := range strings.Fields(name) {
		if len([]rune(word)) > 2 && len([]rune(str)) < 2 {
			str += strings.ToUpper(string([]rune(word)[:1]))
		}
	}
	return str
}

// Nomi e descrizioni

func WeaponTypeName(t weapon.WeaponType) string {
	return [weapon.TypeCount]string{
		weapon.Sword:    "Spada",
		weapon.Bow:      "Arco",
		weapon.Axe:      "Ascia",
		weapon.Catalyst: "Catalizzatore",
	}[t]
}

func WeaponSetName(s weapon.WeaponSet) string {
	if s == weapon.Std {
		return "Standard"
	}
	return s.String()
}

func WeaponName(t weapon.WeaponType, s weapon.WeaponSet) string {
	return WeaponTypeName(t) + " · " + WeaponSetName(s)
}

func StatLine(s stat.Stat) string {
	unit := ""
	if s.Kind == stat.Percent {
		unit = "%"
	}
	return fmt.Sprintf("%s +%s%s", s.Name, strconv.FormatFloat(s.Value, 'f', -1, 64), unit)
}

func StatLines(stats ...[]stat.Stat) []string {
	lines := []string{}
	for _, group := range stats {
		for _, s := range group {
			if s.Value != 0 {
				lines = append(lines, StatLine(s))
			}
		}
	}
	return lines
}

func DescribeWeapon(w *weapon.Weapon) string {
	return fmt.Sprintf("%s\nRarità %d · Livello %d/%d\n%s", WeaponName(w.Type, w.Set), w.Rarity, w.Level, w.MaxLevel,
		strings.Join(StatLines(w.MainStats, w.SubStats), "\n"))
}

// SetBonusLines descrive i bonus di un set di armature
func SetBonusLines(set armor.ArmorSet) []string {
	lines := []string{}
	for _, e := range armors.ArmorEffects[set].Effects {
		lines = append(lines, fmt.Sprintf("%d pezzi: %s", e.RequiredPieces, e.Description))
	}
	return lines
}
