package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Login5Page struct {
	app.Compo

	loginSystem2
}

func (c *Login5Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login5Page: OnMount")

	ctx.Handle("login", c.actionLogin)
	ctx.Handle("logout", c.actionLogout)
}

func (c *Login5Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login5Page: OnNav")
}

func (c *Login5Page) actionLogin(ctx app.Context, action app.Action) {
	slog.InfoContext(ctx.Context, "Login5Page: actionLogin")
	blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login action started"))

	c.login(ctx)
}

func (c *Login5Page) actionLogout(ctx app.Context, action app.Action) {
	slog.InfoContext(ctx.Context, "Login5Page: actionLogout")
	blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout action started"))

	c.logout(ctx)
}

func (c *Login5Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.H1().Text("Login 5"),
			app.P().Body(
				app.Text("This simulates a simple login page, where the login button disappears upon login."),
				app.Text(" "),
				app.Text("This uses actions to move all logic to the page."),
				app.Text(" "),
				app.Text("The buttons just trigger the actions."),
			),
			blazar.Card().
				Body(
					Stats().Values(c.stats()),
				),
			blazar.Card().
				HeadlineText("Blazar").
				Body(
					app.If(c.loggingIn, func() app.UI {
						return app.Div().
							Text("Logging in...")
					}).ElseIf(!c.loggedIn, func() app.UI {
						return blazar.Button().
							Label("Login").
							Disabled(c.loggingIn).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Login5Page: Login button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

								ctx.NewAction("login")
							})
					}).Else(func() app.UI {
						return blazar.Button().
							Label("Logout").
							Disabled(c.loggingIn || !c.loggedIn).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Login5Page: Logout button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

								ctx.NewAction("logout")
							})
					}),
				),
			blazar.Card().
				HeadlineText("Go-App").
				Body(
					app.If(c.loggingIn, func() app.UI {
						return app.Div().
							Text("Logging in...")
					}).ElseIf(!c.loggedIn, func() app.UI {
						return app.Button().
							Text("Login").
							Disabled(c.loggingIn).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Login5Page: Login button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

								ctx.NewAction("login")
							})
					}).Else(func() app.UI {
						return app.Button().
							Text("Logout").
							Disabled(c.loggingIn || !c.loggedIn).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Login5Page: Logout button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

								ctx.NewAction("logout")
							})
					}),
				),
		)
}
