package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Sublayout2IndexPage struct {
	app.Compo
}

func (c *Sublayout2IndexPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sublayout2IndexPage: OnMount")
}

func (c *Sublayout2IndexPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sublayout2IndexPage: OnNav")
}

func (c *Sublayout2IndexPage) Render() app.UI {
	return blazar.Page().
		Body(
			app.P().Text("This is a sublayout index page."),
		)
}
