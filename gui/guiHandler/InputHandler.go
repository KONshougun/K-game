package guihandler

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func IsMousePressed(mouseBtn ebiten.MouseButton, area *Area) bool {
	if !ebiten.IsMouseButtonPressed(mouseBtn) {
		return false
	}
	return area == nil || area.IsIn(ebiten.CursorPositionF())
}

// IsMouseOver indica se il cursore si trova sull'area
func IsMouseOver(area Area) bool {
	return area.IsIn(ebiten.CursorPositionF())
}

// IsClicked indica se in questo tick è stato fatto clic sinistro sull'area
func IsClicked(area Area) bool {
	return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && IsMouseOver(area)
}

// Il cursore a manina va richiesto a ogni tick: gui.GameStruct lo applica a fine Update
var pointerRequested bool

func RequestPointer() {
	pointerRequested = true
}

func ApplyCursor() {
	shape := ebiten.CursorShapeDefault
	if pointerRequested {
		shape = ebiten.CursorShapePointer
	}
	pointerRequested = false
	if ebiten.CursorShape() != shape {
		ebiten.SetCursorShape(shape)
	}
}
