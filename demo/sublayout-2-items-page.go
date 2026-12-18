package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Sublayout2ItemsPage struct {
	app.Compo
}

func (c *Sublayout2ItemsPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sublayout2ItemsPage: OnMount")
}

func (c *Sublayout2ItemsPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sublayout2ItemsPage: OnNav")
}

func (c *Sublayout2ItemsPage) Render() app.UI {
	return blazar.Page().
		Body(
			app.P().Text("This is a list of items."),
			blazar.Card().
				Body(
					blazar.Button().
						Label("Item 1").
						To("#!/sublayout/items/1"),
					blazar.Button().
						Label("Item 2").
						To("#!/sublayout/items/2"),
				),
		)
}
