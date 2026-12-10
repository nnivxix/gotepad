package app

import (
	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/theme/modern"
	"github.com/golang-gui/goui/ui"
)

// Run starts the Gotepad window and blocks until it is closed.
func Run() error {
	// The document lives outside the build function so it persists across rebuilds.
	doc := ui.NewTextModel("")

	// Key controllers can only be attached once the editor is mounted, so this
	// is done from the window's first paint.
	keysInstalled := false

	// Recount on every document change (typing, paste, undo, SetText).
	stats := ui.MakeState(countText(doc.Text()))
	changed := doc.ConnectChange(func(ui.TextChange) {
		stats.Set(countText(doc.Text()))
	})
	defer changed.Disconnect()

	err := ui.Run("id.hanasa.gotepad", func(app ui.App) ui.RootView {
		return ui.Root().
			StyleSheet(styleSheet(app.Settings())).
			Windows(
				ui.Window("main").
					Title("Gotepad").
					Size(800, 600).
					OnAfterPaint(func(_ gui.Painter, _ geometry.Rectangle) {
						if keysInstalled {
							return
						}
						if tv, ok := app.FindWidget("main", "editor").(*gui.TextView); ok {
							keysInstalled = true
							installCommandArrowKeys(tv)
						}
					}).
					Content(
						ui.VBox(
							ui.ScrollView(
								ui.TextView().
									ID("editor").
									Model(doc).
									AcceptsTab(true),
							).Style("text-view").MainWeight(1),
							// Status bar: only this part rebuilds when stats change.
							ui.HBox(
								ui.Build(func() ui.View {
									return ui.Label(stats.Get().String()).
										ID("stats").
										Style(modern.MutedText)
								}),
							).MainAlign(layout.MainCenter),
						).CrossAlign(layout.CrossStretch).Spacing(6).Padding(0),
					),
			)
	})
	return err
}
