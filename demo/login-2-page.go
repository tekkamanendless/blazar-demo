package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Login2Page struct {
	app.Compo

	loginSystem2
}

func (c *Login2Page) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login2Page: OnMount")
}

func (c *Login2Page) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Login2Page: OnNav")
}

func (c *Login2Page) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.H1().Text("Login 2"),
			app.P().Body(
				app.Text("This simulates a simple login page, where the login button is always present."),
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
					blazar.Button().
						Label("Login").
						Disabled(c.loggingIn || c.loggedIn).
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							slog.InfoContext(ctx.Context, "Login2Page: Login button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

							c.login(ctx)
						}),
					blazar.Button().
						Label("Logout").
						Disabled(c.loggingIn || !c.loggedIn).
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							slog.InfoContext(ctx.Context, "Login2Page: Logout button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

							c.logout(ctx)
						}),
				),
			blazar.Card().
				HeadlineText("Go-App").
				Body(
					app.Button().
						Text("Login").
						Disabled(c.loggingIn || c.loggedIn).
						OnClick(func(ctx app.Context, e app.Event) {
							slog.InfoContext(ctx.Context, "Login2Page: Login button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

							c.login(ctx)
						}),
					app.Button().
						Text("Logout").
						Disabled(c.loggingIn || !c.loggedIn).
						OnClick(func(ctx app.Context, e app.Event) {
							slog.InfoContext(ctx.Context, "Login2Page: Logout button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

							c.logout(ctx)
						}),
				),
		)
}
