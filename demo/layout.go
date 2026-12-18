package demo

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Layout struct {
	app.Compo
	router.LayoutComponent
}

var _ router.Layout = (*Layout)(nil)
var _ app.Mounter = (*Layout)(nil)

func (c *Layout) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Layout: OnMount")
}

func (c *Layout) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Layout: OnNav", "url", ctx.Page().URL())
}

func (c *Layout) Render() app.UI {
	slog.InfoContext(context.TODO(), "Layout: Render")

	mainLayout := blazar.MainLayout().
		HeadlineText("Blazar Demo").
		DrawerBody(
			blazar.Item().
				Icon(tabler.IconOutlineHome).
				Label("Home").
				To("/"),
			blazar.Item().
				Icon(tabler.IconOutlineUser).
				Label("Login 1").
				To("/login-1"),
			blazar.Item().
				Icon(tabler.IconOutlineUser).
				Label("Login 2").
				To("/login-2"),
			blazar.Item().
				Icon(tabler.IconOutlineUser).
				Label("Login 3").
				To("/login-3"),
			blazar.Item().
				Icon(tabler.IconOutlineUser).
				Label("Login 4").
				To("/login-4"),
			blazar.Item().
				Icon(tabler.IconOutlineUser).
				Label("Login 5").
				To("/login-5"),
			blazar.Item().
				Icon(tabler.IconOutlineArrowsSort).
				Label("Sort 1").
				To("/sort-1"),
			blazar.Item().
				Icon(tabler.IconOutlineArrowsSort).
				Label("Sort 2").
				To("/sort-2"),
			blazar.Item().
				Icon(tabler.IconOutlineArrowsSort).
				Label("Sort 3").
				To("/sort-3"),
			blazar.Item().
				Icon(tabler.IconOutlineArrowsSort).
				Label("Sort 4").
				To("/sort-4"),
			blazar.Item().
				Icon(tabler.IconOutlineArrowsSort).
				Label("Sort 5").
				To("/sort-5"),
			blazar.Item().
				Icon(tabler.IconOutlineArrowsSort).
				Label("Sort 6").
				To("/sort-6"),
			blazar.Item().
				Icon(tabler.IconOutlineArrowsSort).
				Label("Sort 7").
				To("/sort-7"),
			blazar.Item().
				Icon(tabler.IconOutlineComponents).
				Label("Sublayout").
				To("/sublayout"),
			blazar.Item().
				Icon(tabler.IconOutlineComponents).
				Label("Sublayout 2").
				To("/#!/sublayout"),
		).
		Body(c.LayoutView())

	return mainLayout
}
