package main

import (
	"math"

	"github.com/egoist/mygo"
)

const flyoutGap = 6

func flyoutContains(r mygo.Rectangle, p mygo.Point) bool {
	return r.Width > 0 && r.Height > 0 && p.X >= r.X && p.X < r.X+r.Width && p.Y >= r.Y && p.Y < r.Y+r.Height
}

func selectFlyoutDisplay(trayRect mygo.Rectangle, cursor mygo.Point, displays []mygo.Display, primary mygo.Display, fromTrayClick bool) mygo.Display {
	if !fromTrayClick && trayRect.Width > 0 && trayRect.Height > 0 {
		best, area := primary, 0
		for _, display := range displays {
			b := display.Bounds
			overlap := max(0, min(b.X+b.Width, trayRect.X+trayRect.Width)-max(b.X, trayRect.X)) * max(0, min(b.Y+b.Height, trayRect.Y+trayRect.Height)-max(b.Y, trayRect.Y))
			if overlap > area {
				best, area = display, overlap
			}
		}
		if area > 0 {
			return best
		}
	}
	best, distance := primary, math.Inf(1)
	for _, display := range displays {
		b := display.Bounds
		if b.Width <= 0 || b.Height <= 0 {
			continue
		}
		if flyoutContains(b, cursor) {
			return display
		}
		dx := float64(max(b.X-cursor.X, 0, cursor.X-(b.X+b.Width)))
		dy := float64(max(b.Y-cursor.Y, 0, cursor.Y-(b.Y+b.Height)))
		if next := dx*dx + dy*dy; next < distance {
			best, distance = display, next
		}
	}
	return best
}

func computeFlyoutRect(trayRect mygo.Rectangle, cursor mygo.Point, display mygo.Display, fromTrayClick bool) mygo.Rectangle {
	work := display.WorkArea
	if work.Width <= 0 || work.Height <= 0 {
		work = display.Bounds
	}
	work.Width, work.Height = max(1, work.Width), max(1, work.Height)
	const margin = 10
	center := mygo.Point{X: trayRect.X + trayRect.Width/2, Y: trayRect.Y + trayRect.Height/2}
	validTray := trayRect.Width > 0 && trayRect.Height > 0 && flyoutContains(display.Bounds, center)
	top := work.Y
	// Some external displays report a work area that still includes the menu bar.
	if validTray && trayRect.Y >= display.Bounds.Y && trayRect.Y < display.Bounds.Y+60 {
		top = max(top, trayRect.Y+trayRect.Height)
	}
	availableW, availableH := max(1, work.Width-2*margin), max(1, work.Y+work.Height-top-margin)
	width, height := min(420, availableW), min(680, availableH)
	anchorX := work.X + work.Width/2
	if validTray {
		anchorX = center.X
	} else if fromTrayClick {
		anchorX = cursor.X
	}
	// Tiny work areas shrink the margin as well, keeping even the fallback inside the display.
	left, right := work.X+min(margin, (work.Width-width)/2), work.X+work.Width-min(margin, (work.Width-width)/2)-width
	x := max(left, min(anchorX-width/2, right))
	if top+height > work.Y+work.Height {
		top = work.Y
	}
	y := max(top, min(top+flyoutGap, work.Y+work.Height-min(margin, work.Y+work.Height-top-height)-height))
	return mygo.Rectangle{X: x, Y: y, Width: width, Height: height}
}

func repositionFlyout(w *mygo.Window, fromTrayClick bool) {
	if quitting.Load() || w == nil || w.IsDestroyed() || trayItem == nil {
		return
	}
	trayRect, cursor := trayItem.Bounds(), mygo.Screen.CursorScreenPoint()
	display := selectFlyoutDisplay(trayRect, cursor, mygo.Screen.Displays(), mygo.Screen.PrimaryDisplay(), fromTrayClick)
	r := computeFlyoutRect(trayRect, cursor, display, fromTrayClick)
	// SetSize updates MyGo's retained flyout size; SetBounds then overrides a stale tray anchor.
	w.SetSize(r.Width, r.Height)
	w.SetBounds(r)
}
