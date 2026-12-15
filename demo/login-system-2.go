package demo

import (
	"log/slog"
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// loginSystem2 is a login implementation that uses async functions to handle the login process.
type loginSystem2 struct {
	loggingIn      bool
	loggedIn       bool
	loginCountdown uint
}

func (c *loginSystem2) stats() map[string]any {
	return map[string]any{
		"loggingIn":      c.loggingIn,
		"loggedIn":       c.loggedIn,
		"loginCountdown": c.loginCountdown,
	}
}

func (c *loginSystem2) login(ctx app.Context) {
	c.loggingIn = true
	ctx.Update()

	c.loginCountdown = 5
	ctx.Async(func() {
		slog.InfoContext(ctx.Context, "LoginSystem2: Starting ticker.", "loginCountdown", c.loginCountdown)
		ticker := time.NewTicker(1 * time.Second)
		defer func() {
			ticker.Stop()
			slog.InfoContext(ctx.Context, "LoginSystem2: ticker stopped.")
		}()

		for {
			slog.InfoContext(ctx.Context, "LoginSystem2: ticker loop.", "loginCountdown", c.loginCountdown)
			select {
			case <-ctx.Context.Done():
				slog.InfoContext(ctx.Context, "LoginSystem2: context done.")
				return
			case <-ticker.C:
				slog.InfoContext(ctx.Context, "LoginSystem2: loginCountdown.", "loggedIn", c.loggedIn, "loginCountdown", c.loginCountdown)
				if c.loggedIn || c.loginCountdown == 0 {
					return
				}

				ctx.Dispatch(func(ctx app.Context) {
					c.loginCountdown--
					slog.InfoContext(ctx.Context, "LoginSystem2: loginCountdown", "loginCountdown", c.loginCountdown)
				})
			}

			slog.InfoContext(ctx.Context, "LoginSystem2: bottom of ticker loop.")
		}
	})

	ctx.Async(func() {
		defer func() {
			ctx.Dispatch(func(ctx app.Context) {
				c.loggingIn = false
				slog.InfoContext(ctx.Context, "LoginSystem2: loggingIn", "loggingIn", c.loggingIn)
			})
		}()

		time.Sleep(5 * time.Second)
		blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Good().Text("Login complete"))

		ctx.Dispatch(func(ctx app.Context) {
			c.loggedIn = true
			slog.InfoContext(ctx.Context, "LoginSystem2: loggedIn", "loggedIn", c.loggedIn)
		})
	})
}

func (c *loginSystem2) logout(ctx app.Context) {
	_ = ctx
	c.loggedIn = false
}
