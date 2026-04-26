package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type animation struct {
	start    time.Time
	duration time.Duration
}

func (a *animation) animate(gtx layout.Context, duration time.Duration) {
	a.start = gtx.Now
	a.duration = duration
	gtx.Execute(op.InvalidateCmd{})
}

func (a *animation) stop() {
	a.duration = 0
}

func (a *animation) progress(gtx layout.Context) (bool, float32) {
	if gtx.Now.After(a.start.Add(a.duration)) {
		return false, 0
	}

	gtx.Execute(op.InvalidateCmd{})
	return true, float32(gtx.Now.Sub(a.start)) / float32(a.duration)
}

var anim animation

var boilDurationInput widget.Editor

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Egg Timer"))
		w.Option(app.Size(unit.Dp(400), unit.Dp(600)))

		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()

	app.Main()
}

func run(window *app.Window) error {
	var ops op.Ops
	var startButton widget.Clickable
	th := material.NewTheme()

	for {
		switch e := window.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			boiling, progress := anim.progress(gtx)

			if startButton.Clicked(gtx) {
				if boiling {
					anim.stop()
				} else {
					if progress >= 1 {
						progress = 0
					}

					s := boilDurationInput.Text()
					s = strings.TrimSpace(s)
					f, _ := strconv.ParseFloat(s, 32)
					anim.animate(gtx, time.Duration(f)*time.Second)
				}
			}

			layout.Flex{
				Axis:    layout.Vertical,
				Spacing: layout.SpaceStart,
			}.
				Layout(
					gtx,
					layout.Rigid(eggWidget(progress)),
					layout.Rigid(editorWidget(th, boiling, progress)),
					layout.Rigid(progressBarWidget(th, boiling, progress)),
					layout.Rigid(buttonWidget(th, &startButton, boiling, progress)),
				)

			e.Frame(gtx.Ops)
		}
	}
}

func eggWidget(progress float32) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		// Draw a custom path, shaped like an egg
		var eggPath clip.Path
		op.Offset(image.Pt(gtx.Dp(200), gtx.Dp(125))).Add(gtx.Ops)
		eggPath.Begin(gtx.Ops)
		// Rotate from 0 to 360 degrees
		for deg := 0.0; deg <= 360; deg++ {
			// Egg math (really) at this brilliant site. Thanks!
			// https://observablehq.com/@toja/egg-curve
			// Convert degrees to radians
			rad := deg * math.Pi / 180
			// Trig gives the distance in X and Y direction
			cosT := math.Cos(rad)
			sinT := math.Sin(rad)
			// Constants to define the eggshape
			a := 110.0
			b := 150.0
			d := 20.0
			// The x/y coordinates
			x := a * cosT
			y := -(math.Sqrt(b*b-d*d*cosT*cosT) + d*sinT) * sinT
			// Finally the point on the outline
			p := f32.Pt(float32(x), float32(y))
			// Draw the line to this point
			eggPath.LineTo(p)
		}
		// Close the path
		eggPath.Close()

		// Get hold of the actual clip
		eggArea := clip.Outline{Path: eggPath.End()}.Op()

		// Fill the shape
		// color := color.NRGBA{R: 255, G: 239, B: 174, A: 255}
		color := color.NRGBA{R: 255, G: uint8(239 * (1 - progress)), B: uint8(174 * (1 - progress)), A: 255}
		paint.FillShape(gtx.Ops, color, eggArea)

		d := image.Point{Y: 375}
		return layout.Dimensions{Size: d}
	}
}

func editorWidget(th *material.Theme, boiling bool, progress float32) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		boilDurationInput.SingleLine = true
		boilDurationInput.Alignment = text.Middle

		if boiling && progress < 1 {
			n := (1 - progress) * float32(anim.duration.Seconds())
			s := fmt.Sprintf("%.1f", math.Round(float64(n)*10)/10)
			boilDurationInput.SetText(s)
		}
		margins := layout.Inset{
			Top:    unit.Dp(0),
			Bottom: unit.Dp(40),
			Left:   unit.Dp(170),
			Right:  unit.Dp(170),
		}
		border := widget.Border{
			Color:        color.NRGBA{R: 204, G: 204, B: 204, A: 255},
			CornerRadius: unit.Dp(3),
			Width:        unit.Dp(2),
		}

		ed := material.Editor(th, &boilDurationInput, "sec")
		return margins.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return border.Layout(gtx, ed.Layout)
		})
	}
}

func progressBarWidget(th *material.Theme, boiling bool, progress float32) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		bar := material.ProgressBar(th, progress)

		if boiling && progress < 1 {
			inv := op.InvalidateCmd{At: gtx.Now.Add(time.Second / 25)}
			gtx.Execute(inv)
		}

		return bar.Layout(gtx)
	}
}

func buttonWidget(th *material.Theme, button *widget.Clickable, boiling bool, progress float32) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		margins := layout.Inset{
			Top:    unit.Dp(25),
			Bottom: unit.Dp(25),
			Left:   unit.Dp(35),
			Right:  unit.Dp(35),
		}
		return margins.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			txt := "Start"
			if boiling {
				if progress < 1 {
					txt = "Stop"
				} else {
					txt = "Finished"
				}
			}
			return material.Button(th, button, txt).Layout(gtx)
		})
	}
}
