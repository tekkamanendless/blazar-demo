package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Sort7Page struct {
	app.Compo

	sortSystem1
}

func (c *Sort7Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sort7Page: OnMount")

	c.sortDirection = ""
	c.items = c.getItems()
	c.sortItems()
}

func (c *Sort7Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sort7Page: OnNav")
}

func (c *Sort7Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.H1().Text("Sort 7"),
			app.P().Body(
				app.Text("This a list of items that can be sorted."),
				app.Text(" "),
				app.Text("Each item gets a button with an onclick hander that uses a closure on a copy of the item."),
				app.Text(" "),
				app.Text("The wrapped buttons work exactly like their Go-App counterparts (incorrectly); this time they use public fields to store their information."),
				app.Text(" "),
				app.Text("The Go-App buttons retain the original sort order's onclick handlers, regardless of the sort direction."),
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

						return (Sort7PageButtonInterface)(&Sort7PageButton{
							ILabel: item,
							IOnClick: func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Sort7Page: Item clicked.", "item", item)
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
							},
						})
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
								slog.InfoContext(ctx.Context, "Sort7Page: Item clicked.", "item", item)
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
							})
					}),
				),
		)
}

type Sort7PageButtonInterface interface {
	app.UI

	Render() app.UI
}

type Sort7PageButton struct {
	app.Compo

	ILabel   string
	IOnClick func(ctx app.Context, e htmlevent.MouseEvent)
}

func (b *Sort7PageButton) Render() app.UI {
	return app.Button().
		Text(b.ILabel).
		OnClick(htmlevent.WrapEventAs(b.IOnClick))
}
