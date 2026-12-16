package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type SublayoutIndexPage struct {
	app.Compo
}

func (c *SublayoutIndexPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "SublayoutIndexPage: OnMount")
}

func (c *SublayoutIndexPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "SublayoutIndexPage: OnNav")
}

func (c *SublayoutIndexPage) Render() app.UI {
	return blazar.Page().
		Body(
			app.P().Text("This is a sublayout index page."),
		)
}
