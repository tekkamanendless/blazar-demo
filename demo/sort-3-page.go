package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Sort3Page struct {
	app.Compo

	sortSystem1
}

func (c *Sort3Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sort3Page: OnMount")

	c.sortDirection = ""
	c.items = c.getItems()
	c.sortItems()
}

func (c *Sort3Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sort3Page: OnNav")
}

func (c *Sort3Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.H1().Text("Sort 3"),
			app.P().Body(
				app.Text("This a list of items that can be sorted."),
				app.Text(" "),
				app.Text("Each item gets a button with an onclick hander that uses a closure on a copy of the item."),
				app.Text(" "),
				app.Text("Due to the underlying implementation, the Blazar buttons work as you'd expect."),
				app.Text(" "),
				app.Text("However, the Go-App buttons retain the original sort order's onclick handlers, regardless of the sort direction."),
				app.Text(" "),
				app.Text("Finally, the text above the Blazar buttons has the same problem as the Go-App buttons."),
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
						item := c.items[i]

						return app.Span().
							Style("display", "inline-block").
							Body(
								app.Div().
									Style("display", "flex").
									Style("flex-direction", "column").
									Body(
										app.Span().
											Style("cursor", "pointer").
											Text(item).
											OnClick(func(ctx app.Context, e app.Event) {
												slog.InfoContext(ctx.Context, "Sort3Page: Item clicked.", "item", item)
												blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
											}),
										blazar.Button().
											Label(item).
											OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
												slog.InfoContext(ctx.Context, "Sort3Page: Item clicked.", "item", item)
												blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
											}),
									),
							)
					}),
				),
			blazar.Card().
				HeadlineText("Go-App").
				Body(
					app.Range(c.items).Slice(func(i int) app.UI {
						item := c.items[i]

						return app.Span().
							Style("display", "inline-block").
							Body(
								app.Div().
									Style("display", "flex").
									Style("flex-direction", "column").
									Body(
										app.Span().
											Style("cursor", "pointer").
											Text(item).
											OnClick(func(ctx app.Context, e app.Event) {
												slog.InfoContext(ctx.Context, "Sort3Page: Item clicked.", "item", item)
												blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
											}),
										app.Button().
											Text(item).
											OnClick(func(ctx app.Context, e app.Event) {
												slog.InfoContext(ctx.Context, "Sort3Page: Item clicked.", "item", item)
												blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
											}),
									),
							)
					}),
				),
		)
}
