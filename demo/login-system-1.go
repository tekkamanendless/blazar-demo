package demo

import (
	"log/slog"
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// loginSystem1 is a naive login implementation that does all of its work in the main thread.
type loginSystem1 struct {
	loggingIn      bool
	loggedIn       bool
	loginCountdown uint
}

func (c *loginSystem1) stats() map[string]any {
	return map[string]any{
		"loggingIn":      c.loggingIn,
		"loggedIn":       c.loggedIn,
		"loginCountdown": c.loginCountdown,
	}
}

func (c *loginSystem1) login(ctx app.Context) {
	c.loggingIn = true
	ctx.Update()

	c.loginCountdown = 5
	ctx.Async(func() {
		slog.InfoContext(ctx.Context, "LoginSystem1: Starting ticker.", "loginCountdown", c.loginCountdown)
		ticker := time.NewTicker(1 * time.Second)
		defer func() {
			ticker.Stop()
			slog.InfoContext(ctx.Context, "LoginSystem1: ticker stopped.")
		}()

		for {
			slog.InfoContext(ctx.Context, "LoginSystem1: ticker loop.", "loginCountdown", c.loginCountdown)
			select {
			case <-ctx.Context.Done():
				slog.InfoContext(ctx.Context, "LoginSystem1: context done.")
				return
			case <-ticker.C:
				slog.InfoContext(ctx.Context, "LoginSystem1: loginCountdown.", "loggedIn", c.loggedIn, "loginCountdown", c.loginCountdown)
				if c.loggedIn || c.loginCountdown == 0 {
					return
				}

				ctx.Dispatch(func(ctx app.Context) {
					c.loginCountdown--
					slog.InfoContext(ctx.Context, "LoginSystem1: loginCountdown", "loginCountdown", c.loginCountdown)
				})
			}

			slog.InfoContext(ctx.Context, "LoginSystem1: bottom of ticker loop.")
		}
	})

	defer func() {
		c.loggingIn = false
	}()

	time.Sleep(5 * time.Second)
	blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Good().Text("Login complete"))

	c.loggedIn = true
}

func (c *loginSystem1) logout(ctx app.Context) {
	_ = ctx
	c.loggedIn = false
}
