package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Login1Page struct {
	app.Compo

	loginSystem1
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
			app.H1().Text("Login 1"),
			app.P().Body(
				app.Text("This simulates a simple login page, where the login button is always present."),
				app.Text(" "),
				app.Text("Because everything happens in the onclick handler directly, loggingIn is never actually changed as far as the UI is concerned."),
				app.Text(" "),
				app.Text("The snackbars are also not displayed for the same reason."),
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
							slog.InfoContext(ctx.Context, "Login1Page: Login button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

							c.login(ctx)
						}),
					blazar.Button().
						Label("Logout").
						Disabled(c.loggingIn || !c.loggedIn).
						OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
							slog.InfoContext(ctx.Context, "Login1Page: Logout button clicked")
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
							slog.InfoContext(ctx.Context, "Login1Page: Login button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Login button clicked"))

							c.login(ctx)
						}),
					app.Button().
						Text("Logout").
						Disabled(c.loggingIn || !c.loggedIn).
						OnClick(func(ctx app.Context, e app.Event) {
							slog.InfoContext(ctx.Context, "Login1Page: Logout button clicked")
							blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Text("Logout button clicked"))

							c.logout(ctx)
						}),
				),
		)
}
