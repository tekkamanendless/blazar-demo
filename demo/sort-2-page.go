package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Sort2Page struct {
	app.Compo

	sortSystem1
}

func (c *Sort2Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sort2Page: OnMount")

	c.sortDirection = ""
	c.items = c.getItems()
	c.sortItems()
}

func (c *Sort2Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sort2Page: OnNav")
}

func (c *Sort2Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.H1().Text("Sort 2"),
			app.P().Body(
				app.Text("This a list of items that can be sorted."),
				app.Text(" "),
				app.Text("Each item gets a button with an onclick hander that uses a closure on the index of the item."),
				app.Text(" "),
				app.Text("With this approach, both the Blazar and the Go-App buttons work as you'd expect."),
			),
			blazar.Card().
				Body(
					Stats().Values(c.stats()),
				),
			blazar.Card().
				Body(
					blazar.Button().
						Label("Sort Ascending").
						Disabled(c.sortDirection == "ascending").
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							c.sortDirection = "ascending"
							c.sortItems()
						}),
					blazar.Button().
						Label("Sort Descending").
						Disabled(c.sortDirection == "descending").
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							c.sortDirection = "descending"
							c.sortItems()
						}),
				),
			blazar.Card().
				HeadlineText("Blazar").
				Body(
					app.Range(c.items).Slice(func(i int) app.UI {
						return blazar.Button().
							Label(c.items[i]).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Sort2Page: Item clicked.", "item", c.items[i])
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+c.items[i]))
							})
					}),
				),
			blazar.Card().
				HeadlineText("Go-App").
				Body(
					app.Range(c.items).Slice(func(i int) app.UI {
						return app.Button().
							Text(c.items[i]).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Sort2Page: Item clicked.", "item", c.items[i])
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+c.items[i]))
							})
					}),
				),
		)
}
