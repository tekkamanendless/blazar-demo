package demo

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Login1Page struct {
	app.Compo

	loggingIn bool
	loggedIn  bool
}

func (c *Login1Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login1Page: OnMount")
}

func (c *Login1Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login1Page: OnNav")
}

func (c *Login1Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.P().Text("This simulates a simple login page, where the login button is always present."),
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
					blazar.Button().
						Label("Login").
						Disabled(c.loggingIn || c.loggedIn).
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							slog.InfoContext(ctx.Context, "Login1Page: Login button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

							c.loggingIn = true
							ctx.Async(func() {
								ctx.Defer(func(ctx app.Context) {
									c.loggingIn = false
								})

								time.Sleep(5 * time.Second)
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Good().Text("Login complete"))

								ctx.Dispatch(func(ctx app.Context) {
									c.loggedIn = true
								})
							})
						}),
					blazar.Button().
						Label("Logout").
						Disabled(c.loggingIn || !c.loggedIn).
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							slog.InfoContext(ctx.Context, "Login1Page: Logout button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

							c.loggedIn = false
						}),
				),
			blazar.Card().
				Body(
					app.Button().
						Text("Login").
						Disabled(c.loggingIn || c.loggedIn).
						OnClick(func(ctx app.Context, e app.Event) {
							slog.InfoContext(ctx.Context, "Login1Page: Login button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

							c.loggingIn = true
							ctx.Async(func() {
								ctx.Defer(func(ctx app.Context) {
									c.loggingIn = false
								})

								time.Sleep(5 * time.Second)
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Good().Text("Login complete"))

								ctx.Dispatch(func(ctx app.Context) {
									c.loggedIn = true
								})
							})
						}),
					app.Button().
						Text("Logout").
						Disabled(c.loggingIn || !c.loggedIn).
						OnClick(func(ctx app.Context, e app.Event) {
							slog.InfoContext(ctx.Context, "Login1Page: Logout button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

							c.loggedIn = false
						}),
				),
		)
}
