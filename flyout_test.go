package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestSelectFlyoutDisplay(t *testing.T) {
	left := mygo.Display{ID: 1, Bounds: mygo.Rectangle{X: 0, Y: 0, Width: 1512, Height: 982}}
	right := mygo.Display{ID: 2, Bounds: mygo.Rectangle{X: 1512, Y: 0, Width: 3008, Height: 1692}}
	upper := mygo.Display{ID: 3, Bounds: mygo.Rectangle{X: -400, Y: -1692, Width: 3008, Height: 1692}}
	for _, test := range []struct {
		name     string
		tray     mygo.Rectangle
		cursor   mygo.Point
		displays []mygo.Display
		click    bool
		want     int64
	}{
		{"left screen", mygo.Rectangle{X: 1400, Width: 24, Height: 24}, mygo.Point{X: 1420, Y: 12}, []mygo.Display{left, right}, true, 1},
		{"right screen corrects stale tray", mygo.Rectangle{X: 1400, Width: 24, Height: 24}, mygo.Point{X: 4200, Y: 12}, []mygo.Display{left, right}, true, 2},
		{"left screen corrects stale tray", mygo.Rectangle{X: 4200, Width: 24, Height: 24}, mygo.Point{X: 1420, Y: 12}, []mygo.Display{left, right}, true, 1},
		{"menu action keeps tray screen", mygo.Rectangle{X: 4200, Width: 24, Height: 24}, mygo.Point{X: 1200, Y: 200}, []mygo.Display{left, right}, false, 2},
		{"negative upper screen", mygo.Rectangle{X: 1400, Width: 24, Height: 24}, mygo.Point{X: 2000, Y: -1680}, []mygo.Display{left, upper}, true, 3},
		{"empty tray uses cursor", mygo.Rectangle{}, mygo.Point{X: 2500, Y: 700}, []mygo.Display{left, right}, false, 2},
		{"missing tray screen uses cursor", mygo.Rectangle{X: 9000, Width: 24, Height: 24}, mygo.Point{X: 2500, Y: 700}, []mygo.Display{left, right}, false, 2},
		{"nearest screen", mygo.Rectangle{}, mygo.Point{X: 4700, Y: 700}, []mygo.Display{left, right}, true, 2},
		{"boundary belongs to right", mygo.Rectangle{}, mygo.Point{X: 1512, Y: 12}, []mygo.Display{left, right}, true, 2},
		{"no screen falls back to primary", mygo.Rectangle{}, mygo.Point{}, nil, false, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := selectFlyoutDisplay(test.tray, test.cursor, test.displays, left, test.click); got.ID != test.want {
				t.Fatalf("screen = %d, want %d", got.ID, test.want)
			}
		})
	}
}

func TestComputeFlyoutRectStaysInsideWorkArea(t *testing.T) {
	for _, test := range []struct {
		name         string
		bounds, work mygo.Rectangle
		wantW, wantH int
	}{
		{"internal 1512x982", mygo.Rectangle{Width: 1512, Height: 982}, mygo.Rectangle{Y: 38, Width: 1512, Height: 908}, 420, 680},
		{"external 3008x1692", mygo.Rectangle{X: 1512, Width: 3008, Height: 1692}, mygo.Rectangle{X: 1512, Y: 26, Width: 3008, Height: 1612}, 420, 680},
		{"upper negative coordinates", mygo.Rectangle{X: -400, Y: -1692, Width: 3008, Height: 1692}, mygo.Rectangle{X: -400, Y: -1666, Width: 3008, Height: 1620}, 420, 680},
		{"1280x720 bottom Dock", mygo.Rectangle{Width: 1280, Height: 720}, mygo.Rectangle{Y: 24, Width: 1280, Height: 630}, 420, 620},
		{"1024x640 bottom Dock", mygo.Rectangle{Width: 1024, Height: 640}, mygo.Rectangle{Y: 24, Width: 1024, Height: 550}, 420, 540},
		{"left Dock", mygo.Rectangle{Width: 1512, Height: 982}, mygo.Rectangle{X: 80, Y: 38, Width: 1432, Height: 944}, 420, 680},
		{"right Dock", mygo.Rectangle{Width: 1512, Height: 982}, mygo.Rectangle{Y: 38, Width: 1432, Height: 944}, 420, 680},
		{"narrow display", mygo.Rectangle{X: -380, Width: 380, Height: 480}, mygo.Rectangle{X: -380, Y: 24, Width: 380, Height: 456}, 360, 446},
		{"tiny work area", mygo.Rectangle{X: -20, Y: -10, Width: 18, Height: 12}, mygo.Rectangle{X: -20, Y: -10, Width: 18, Height: 12}, 1, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			display := mygo.Display{Bounds: test.bounds, WorkArea: test.work}
			for _, cursor := range []mygo.Point{{X: test.bounds.X, Y: test.bounds.Y}, {X: test.bounds.X + test.bounds.Width - 1, Y: test.bounds.Y}, {X: 9000, Y: 9000}} {
				r := computeFlyoutRect(mygo.Rectangle{}, cursor, display, true)
				if r.Width != test.wantW || r.Height != test.wantH || r.X < test.work.X || r.Y < test.work.Y || r.X+r.Width > test.work.X+test.work.Width || r.Y+r.Height > test.work.Y+test.work.Height {
					t.Fatalf("rect %+v is not sized and contained in %+v", r, test.work)
				}
			}
		})
	}
}

func TestComputeFlyoutRectAvoidsMenuBar(t *testing.T) {
	for _, test := range []struct {
		name         string
		bounds, work mygo.Rectangle
		tray         mygo.Rectangle
		wantY, wantH int
	}{
		{"P275MV visible frame includes menu bar", mygo.Rectangle{X: 1512, Y: -458, Width: 3008, Height: 1692}, mygo.Rectangle{X: 1512, Y: -458, Width: 3008, Height: 1692}, mygo.Rectangle{X: 3727, Y: -455, Width: 36, Height: 24}, -425, 680},
		{"short screen shrinks below menu bar", mygo.Rectangle{Width: 1280, Height: 300}, mygo.Rectangle{Width: 1280, Height: 300}, mygo.Rectangle{X: 900, Y: 3, Width: 36, Height: 24}, 27, 263},
		{"Color LCD work area already excludes menu bar", mygo.Rectangle{Width: 1512, Height: 982}, mygo.Rectangle{Y: 38, Width: 1512, Height: 908}, mygo.Rectangle{X: 1300, Y: 3, Width: 36, Height: 24}, 44, 680},
		{"stale tray on another screen", mygo.Rectangle{X: 1512, Y: -458, Width: 3008, Height: 1692}, mygo.Rectangle{X: 1512, Y: -458, Width: 3008, Height: 1692}, mygo.Rectangle{X: 1300, Y: 3, Width: 36, Height: 24}, -452, 680},
		{"tray away from top edge", mygo.Rectangle{Width: 1280, Height: 720}, mygo.Rectangle{Width: 1280, Height: 720}, mygo.Rectangle{X: 900, Y: 61, Width: 36, Height: 24}, 6, 680},
		{"tiny work area cannot fit tray", mygo.Rectangle{Width: 1280, Height: 300}, mygo.Rectangle{Width: 1280, Height: 1}, mygo.Rectangle{X: 900, Y: 3, Width: 36, Height: 24}, 0, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := computeFlyoutRect(test.tray, mygo.Point{}, mygo.Display{Bounds: test.bounds, WorkArea: test.work}, true)
			if r.Y != test.wantY || r.Height != test.wantH || r.Y < test.work.Y || r.Y+r.Height > test.work.Y+test.work.Height {
				t.Fatalf("rect = %+v, want y %d height %d inside %+v", r, test.wantY, test.wantH, test.work)
			}
		})
	}
}

func TestComputeFlyoutRectAnchorsAndFallback(t *testing.T) {
	display := mygo.Display{Bounds: mygo.Rectangle{Width: 1512, Height: 982}, WorkArea: mygo.Rectangle{Y: 38, Width: 1512, Height: 908}}
	for _, test := range []struct {
		name   string
		tray   mygo.Rectangle
		cursor mygo.Point
		click  bool
		x      int
	}{
		{"valid tray center", mygo.Rectangle{X: 900, Width: 24, Height: 24}, mygo.Point{X: 1200}, true, 702},
		{"stale tray uses click", mygo.Rectangle{X: 4200, Width: 24, Height: 24}, mygo.Point{X: 1200}, true, 990},
		{"empty tray menu action centers", mygo.Rectangle{}, mygo.Point{X: 1200}, false, 546},
		{"edge is clamped", mygo.Rectangle{X: 1490, Width: 20, Height: 24}, mygo.Point{}, false, 1082},
	} {
		t.Run(test.name, func(t *testing.T) {
			if r := computeFlyoutRect(test.tray, test.cursor, display, test.click); r.X != test.x || r.Y != 44 {
				t.Fatalf("rect = %+v, want x %d y 44", r, test.x)
			}
		})
	}
	display.WorkArea = mygo.Rectangle{}
	if r := computeFlyoutRect(mygo.Rectangle{}, mygo.Point{}, display, false); r.Width != 420 || r.Height != 680 || r.Y != 6 {
		t.Fatalf("invalid WorkArea fallback = %+v", r)
	}
}
