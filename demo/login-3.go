package demo

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Login3Page struct {
	app.Compo

	loggingIn bool
	loggedIn  bool
}

func (c *Login3Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login3Page: OnMount")
}

func (c *Login3Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login3Page: OnNav")
}

func (c *Login3Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.P().Body(
				app.Text("This simulates a simple login page, where the login button disappears upon login."),
				app.Text(" "),
				app.Text("This BREAKS because the app.Context is invalidated after loggingIn is set to true because the login button is removed."),
				app.Text(" "),
				app.Text("The final ctx.Dispatch that sets loggedIn to true is never called because the context is invalid."),
			),
			blazar.Card().
				Body(
					app.Table().
						Body(
							app.Tr().
								Body(
									app.Td().Text("loggingIn"),
									app.Td().Text(fmt.Sprintf("%t", c.loggingIn)),
								),
							app.Tr().
								Body(
									app.Td().Text("loggedIn"),
									app.Td().Text(fmt.Sprintf("%t", c.loggedIn)),
								),
						),
				),
			blazar.Card().
				Body(
					app.If(c.loggingIn, func() app.UI {
						return app.Div().
							Text("Logging in...")
					}).ElseIf(!c.loggedIn, func() app.UI {
						return blazar.Button().
							Label("Login").
							Disabled(c.loggingIn).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Login3Page: Login button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

								c.loggingIn = true
								ctx.Async(func() {
									ctx.Defer(func(ctx app.Context) {
										c.loggingIn = false

										ctx.Update()
									})

									time.Sleep(5 * time.Second)
									blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Good().Text("Login complete"))

									ctx.Dispatch(func(ctx app.Context) {
										//c.loggingIn = false
										c.loggedIn = true
									})
								})
							})
					}).Else(func() app.UI {
						return blazar.Button().
							Label("Logout").
							Disabled(c.loggingIn || !c.loggedIn).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Login3Page: Logout button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

								c.loggedIn = false
							})
					}),
				),
			blazar.Card().
				Body(
					app.If(c.loggingIn, func() app.UI {
						return app.Div().
							Text("Logging in...")
					}).ElseIf(!c.loggedIn, func() app.UI {
						return app.Button().
							Text("Login").
							Disabled(c.loggingIn).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Login3Page: Login button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

								c.loggingIn = true
								ctx.Async(func() {
									ctx.Defer(func(ctx app.Context) {
										c.loggingIn = false

										ctx.Update()
									})

									time.Sleep(5 * time.Second)
									blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Good().Text("Login complete"))

									ctx.Dispatch(func(ctx app.Context) {
										//c.loggingIn = false
										c.loggedIn = true
									})
								})
							})
					}).Else(func() app.UI {
						return app.Button().
							Text("Logout").
							Disabled(c.loggingIn || !c.loggedIn).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Login3Page: Logout button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

								c.loggedIn = false
							})
					}),
				),
		)
}
