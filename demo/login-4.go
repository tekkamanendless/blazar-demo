package demo

import (
	"log/slog"
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Login4Page struct {
	app.Compo

	loggingIn bool
	loggedIn  bool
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

	c.loggingIn = true
	ctx.Async(func() {
		defer func() {
			ctx.Dispatch(func(ctx app.Context) {
				c.loggingIn = false
			})
		}()

		time.Sleep(5 * time.Second)
		blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Good().Text("Login complete"))

		ctx.Dispatch(func(ctx app.Context) {
			c.loggedIn = true
		})
	})
}

func (c *Login4Page) actionLogout(ctx app.Context, action app.Action) {
	slog.InfoContext(ctx.Context, "Login4Page: actionLogout")
	blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout action started"))

	c.loggedIn = false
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
					Stats().Values(
						map[string]any{
							"loggingIn": c.loggingIn,
							"loggedIn":  c.loggedIn,
						},
					),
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
