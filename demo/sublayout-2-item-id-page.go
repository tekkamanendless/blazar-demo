package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Sublayout2ItemIDPage struct {
	app.Compo

	itemID   string
	itemName string
}

func (c *Sublayout2ItemIDPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sublayout2ItemIDPage: OnMount")
}

func (c *Sublayout2ItemIDPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sublayout2ItemIDPage: OnNav")

	router.GetActiveRoute(ctx).ReadVariable("item_id", &c.itemID)
	router.GetActiveRoute(ctx).ReadVariable("item_name", &c.itemName)

	slog.InfoContext(ctx.Context, "Sublayout2ItemIDPage: OnNav", "itemID", c.itemID, "itemName", c.itemName)
}

func (c *Sublayout2ItemIDPage) Render() app.UI {
	slog.InfoContext(context.TODO(), "Sublayout2ItemIDPage: Render", "itemID", c.itemID, "itemName", c.itemName)

	if c.itemID == "" {
		return blazar.Page().
			Body(
				app.P().Text("Loading..."),
				app.P().Text("This will be shown until the item ID is loaded during the OnNav function, which will only be called after the routing is complete."),
			)
	}

	return blazar.Page().
		Body(
			app.P().Text("This is item ID: "+c.itemID),
			app.P().Text("If navigating here from a different item, the original one will remain until the new one is loaded after routing is complete."),
			blazar.Card().
				Body(
					app.P().Text("ID: "+c.itemID),
					app.P().Text("Name: "+c.itemName),
				),
		)
}
