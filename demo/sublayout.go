package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Sublayout struct {
	app.Compo
	router.LayoutComponent
}

var _ router.Layout = (*Sublayout)(nil)
var _ app.Mounter = (*Sublayout)(nil)

func (c *Sublayout) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sublayout: OnMount")
}

func (c *Sublayout) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Sublayout: OnNav", "url", ctx.Page().URL())
}

func (c *Sublayout) Render() app.UI {
	slog.InfoContext(context.TODO(), "Sublayout: Render")

	mainLayout := blazar.MainLayout().
		HeadlineText("Sublayout").
		DrawerBody(
			blazar.Item().
				Icon(tabler.IconOutlineHome).
				Label("Sublayout").
				To("/sublayout"),
			blazar.Item().
				Icon(tabler.IconOutlineComponents).
				Label("Items").
				To("/sublayout/items"),
			blazar.Item().
				Icon(tabler.IconOutlineComponents).
				Label("Item 1").
				To("/sublayout/items/1"),
			blazar.Item().
				Icon(tabler.IconOutlineComponents).
				Label("Item 2").
				To("/sublayout/items/2"),
		).
		Body(c.LayoutView())

	return mainLayout
}
