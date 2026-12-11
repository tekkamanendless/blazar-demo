package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Sort5Page struct {
	app.Compo

	SortSystem1
}

func (c *Sort5Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sort5Page: OnMount")

	c.sortDirection = ""
	c.items = c.getItems()
	c.sortItems()
}

func (c *Sort5Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sort5Page: OnNav")
}

func (c *Sort5Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.P().Body(
				app.Text("This a list of items that can be sorted."),
				app.Text(" "),
				app.Text("Each item gets a button with an onclick hander that uses a closure on a copy of the item."),
				app.Text(" "),
				app.Text("Due to the underlying implementation, the Blazar buttons work as you'd expect."),
				app.Text(" "),
				app.Text("However, the Go-App buttons retain the original sort order's onclick handlers, regardless of the sort direction."),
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
				HeadlineText("Wrapped").
				Body(
					app.Range(c.items).Slice(func(i int) app.UI {
						item := c.items[i]

						return &Sort5PageButton{
							label: item,
							onClick: func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Sort5Page: Item clicked.", "item", item)
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
							},
						}
					}),
				),
			blazar.Card().
				HeadlineText("Go-App").
				Body(
					app.Range(c.items).Slice(func(i int) app.UI {
						item := c.items[i]

						return app.Button().
							Text(item).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Sort5Page: Item clicked.", "item", item)
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
							})
					}),
				),
		)
}

type Sort5PageButton struct {
	app.Compo

	label   string
	onClick func(ctx app.Context, e app.Event)
}

func (b *Sort5PageButton) Render() app.UI {
	return app.Button().
		Text(b.label).
		OnClick(b.onClick)
}
