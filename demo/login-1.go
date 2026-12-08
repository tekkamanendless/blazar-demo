package demo

import (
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
			app.P().Body(
				app.Text("This simulates a simple login page, where the login button is always present."),
				app.Text(" "),
				app.Text("The onclick handler sets loggingIn and then does the rest of the work in an async function."),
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
					blazar.Button().
						Label("Login").
						Disabled(c.loggingIn || c.loggedIn).
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							slog.InfoContext(ctx.Context, "Login1Page: Login button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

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
				HeadlineText("Go-App").
				Body(
					app.Button().
						Text("Login").
						Disabled(c.loggingIn || c.loggedIn).
						OnClick(func(ctx app.Context, e app.Event) {
							slog.InfoContext(ctx.Context, "Login1Page: Login button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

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
