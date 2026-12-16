package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type SublayoutItemIDPage struct {
	app.Compo

	itemID   string
	itemName string
}

func (c *SublayoutItemIDPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "SublayoutItemIDPage: OnMount")
}

func (c *SublayoutItemIDPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "SublayoutItemIDPage: OnNav")

	router.GetActiveRoute(ctx).ReadVariable("item_id", &c.itemID)
	router.GetActiveRoute(ctx).ReadVariable("item_name", &c.itemName)

	slog.InfoContext(ctx.Context, "SublayoutItemIDPage: OnNav", "itemID", c.itemID, "itemName", c.itemName)
}

func (c *SublayoutItemIDPage) Render() app.UI {
	slog.InfoContext(context.TODO(), "SublayoutItemIDPage: Render", "itemID", c.itemID, "itemName", c.itemName)

	if c.itemID == "" {
		return blazar.Page().
			Body(
				app.P().Text("Loading..."),
			)
	}

	return blazar.Page().
		Body(
			app.P().Text("This is item ID: "+c.itemID),
			blazar.Card().
				Body(
					app.P().Text("ID: "+c.itemID),
					app.P().Text("Name: "+c.itemName),
				),
		)
}
