package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Login4Page struct {
	app.Compo

	LoginSystem2
}

func (c *Login4Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login4Page: OnMount")

	ctx.Handle("login", c.actionLogin)
	ctx.Handle("logout", c.actionLogout)
}

func (c *Login4Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login4Page: OnNav")
}

func (c *Login4Page) actionLogin(ctx app.Context, action app.Action) {
	slog.InfoContext(ctx.Context, "Login4Page: actionLogin")
	blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login action started"))

	c.login(ctx)
}

func (c *Login4Page) actionLogout(ctx app.Context, action app.Action) {
	slog.InfoContext(ctx.Context, "Login4Page: actionLogout")
	blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout action started"))

	c.logout(ctx)
}

func (c *Login4Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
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
								slog.InfoContext(ctx.Context, "Login4Page: Login button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

								ctx.NewAction("login")
							})
					}).Else(func() app.UI {
						return blazar.Button().
							Label("Logout").
							Disabled(c.loggingIn || !c.loggedIn).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Login4Page: Logout button clicked")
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
								slog.InfoContext(ctx.Context, "Login4Page: Login button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

								ctx.NewAction("login")
							})
					}).Else(func() app.UI {
						return app.Button().
							Text("Logout").
							Disabled(c.loggingIn || !c.loggedIn).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Login4Page: Logout button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

								ctx.NewAction("logout")
							})
					}),
				),
		)
}
