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
				app.Text("The wrapped buttons work as you would expect, keeping their original onclick handlers after sorting."),
				app.Text(" "),
				app.Text("This is because the wrapped buttons check the element's event map for the onclick handler each time; they do not store the handler itself in a closure."),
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

						return Sort7PageButton().
							Label(item).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Sort7Page: Item clicked.", "item", item)
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Item clicked: "+item))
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

func Sort7PageButton() *sort7PageButton {
	return &sort7PageButton{}
}

type sort7PageButton struct {
	app.Compo

	ILabel    string
	IEventMap map[string]app.EventHandler
}

var _ app.Composer = (*sort7PageButton)(nil)

func (c *sort7PageButton) Label(label string) *sort7PageButton {
	c.ILabel = label
	return c
}

func (c *sort7PageButton) OnClick(function func(ctx app.Context, e app.Event)) *sort7PageButton {
	if c.IEventMap == nil {
		c.IEventMap = map[string]app.EventHandler{}
	}

	c.IEventMap["click"] = function

	return c
}

func (c *sort7PageButton) Render() app.UI {
	element := app.Button().
		Text(c.ILabel)

	for name := range c.IEventMap {
		// This handler only captures the event *name* and the element, not the event handler itself.
		// This way, each time it's called, it looks up the event handler in the event map.
		handler := func(ctx app.Context, e app.Event) {
			if eventHandler, exists := c.IEventMap[name]; exists {
				eventHandler(ctx, e)
			}
		}
		element.On(name, handler)
	}

	return element
}
