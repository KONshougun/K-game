package guihandler

import "image"

type Area struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

func (a Area) Contains(other Area) bool {
	return other.X >= a.X &&
		other.Y >= a.Y &&
		other.X+other.Width <= a.X+a.Width &&
		other.Y+other.Height <= a.Y+a.Height
}
func (a Area) IsIn(x, y float64) bool {
	return x >= a.X &&
		x <= a.X+a.Width &&
		y >= a.Y &&
		y <= a.Y+a.Height
}

// Inset riduce l'area di d su ogni lato (d negativo la allarga)
func (a Area) Inset(d float64) Area {
	return Area{a.X + d, a.Y + d, a.Width - 2*d, a.Height - 2*d}
}

// Move sposta l'area
func (a Area) Move(dx, dy float64) Area {
	a.X += dx
	a.Y += dy
	return a
}

func (a Area) CenterX() float64 { return a.X + a.Width/2 }
func (a Area) CenterY() float64 { return a.Y + a.Height/2 }

func (a Area) Rect() image.Rectangle {
	return image.Rect(int(a.X), int(a.Y), int(a.X+a.Width), int(a.Y+a.Height))
}

// Centered restituisce un'area w×h centrata in questa
func (a Area) Centered(w, h float64) Area {
	return Area{a.X + (a.Width-w)/2, a.Y + (a.Height-h)/2, w, h}
}
