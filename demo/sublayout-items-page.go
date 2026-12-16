package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type SublayoutItemsPage struct {
	app.Compo
}

func (c *SublayoutItemsPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "SublayoutItemsPage: OnMount")
}

func (c *SublayoutItemsPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "SublayoutItemsPage: OnNav")
}

func (c *SublayoutItemsPage) Render() app.UI {
	return blazar.Page().
		Body(
			app.P().Text("This is a list of items."),
			blazar.Card().
				Body(
					blazar.Button().
						Label("Item 1").
						To("/sublayout/items/1"),
					blazar.Button().
						Label("Item 2").
						To("/sublayout/items/2"),
				),
		)
}
