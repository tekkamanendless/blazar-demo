package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Login3Page struct {
	app.Compo

	loginSystem2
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
			app.H1().Text("Login 3"),
			app.P().Body(
				app.Text("This simulates a simple login page, where the login button is replaced with a logout button upon login."),
				app.Text(" "),
				app.Text("The onclick handler sets loggingIn and then does the rest of the work in an async function."),
			),
			blazar.Card().
				Body(
					Stats().Values(c.stats()),
				),
			blazar.Card().
				HeadlineText("Blazar").
				Body(
					app.If(!c.loggedIn, func() app.UI {
						return blazar.Button().
							Label("Login").
							Disabled(c.loggingIn).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Login3Page: Login button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

								c.login(ctx)
							})
					}),
					app.If(c.loggedIn, func() app.UI {
						return blazar.Button().
							Label("Logout").
							Disabled(c.loggingIn || !c.loggedIn).
							OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
								slog.InfoContext(ctx.Context, "Login3Page: Logout button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

								c.logout(ctx)
							})
					}),
				),
			blazar.Card().
				HeadlineText("Go-App").
				Body(
					app.If(!c.loggedIn, func() app.UI {
						return app.Button().
							Text("Login").
							Disabled(c.loggingIn).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Login3Page: Login button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

								c.login(ctx)
							})
					}),
					app.If(c.loggedIn, func() app.UI {
						return app.Button().
							Text("Logout").
							Disabled(c.loggingIn || !c.loggedIn).
							OnClick(func(ctx app.Context, e app.Event) {
								slog.InfoContext(ctx.Context, "Login3Page: Logout button clicked")
								blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

								c.logout(ctx)
							})
					}),
				),
		)
}
