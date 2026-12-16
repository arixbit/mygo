package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Use a fresh process for each control. Keep the ordinary safe-area padding.
const systemStack = true
const showImmediately = true

func main() {
	mygo.App.WhenReady(func() {
		r := ui.NewRouter("/")
		r.SystemStack = systemStack
		w := mygo.NewWindow(mygo.WindowOptions{Hidden: showImmediately, BackgroundColor: "#502376", Content: ui.View(func() {
			c := ui.Current()
			ui.Effect(func() { fmt.Printf("size=%+v safe=%+v\n", c.Size().Get(), c.SafeArea().Get()) })
			r.View(func(page *ui.Route) {
				if page.Match("/next") {
					page.Title("Next")
					ui.Button("Back").OnClick(r.Back)
					return
				}
				if !page.Match("/") {
					return
				}
				page.Title("Insets")
				ui.ScrollView().Style(s.Size(s.Fill), s.Background(s.RGB(8, 61, 96))).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(10), s.NoShrink(true), s.Background(s.RGB(247, 101, 16)))
					ui.Text(func() string { return fmt.Sprintf("Top %.1f", c.SafeArea().Get().Top) }).Style(s.TextColor(s.RGB(255, 255, 255)))
					ui.Button("Landscape").OnClick(func() { mygo.SetOrientations(mygo.OrientationLandscapeLeft) })
					ui.Button("Portrait").OnClick(func() { mygo.SetOrientations(mygo.OrientationPortrait) })
					ui.Button("Push").OnClick(func() { r.Push("/next") })
					ui.Box().Style(s.Height(1800), s.NoShrink(true))
				})
			})
		})})
		if showImmediately {
			w.Show()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
