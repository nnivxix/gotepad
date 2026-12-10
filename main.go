package main

import (
	"log"

	"github.com/golang-gui/goui/ui"
)

func main() {
	// The document lives outside the build function so it persists across rebuilds.
	doc := ui.NewTextModel("")

	err := ui.Run("com.hanasalabs.Gotepad", func(app ui.App) ui.RootView {
		return ui.Root().
			StyleSheet(styleSheet(app.Settings())).
			Windows(
				ui.Window("main").
					Title("Gotepad").
					Size(800, 600).
					Content(
						ui.ScrollView(
							ui.TextView().
								ID("editor").
								Model(doc).
								AcceptsTab(true).
								Placeholder("Start typing…"),
						).Style("text-view"),
					),
			)
	})
	if err != nil {
		log.Fatal(err)
	}
}
