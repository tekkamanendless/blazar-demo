package demo

import (
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// LoginSystem1 is a naive login implementation that does all of its work in the main thread.
type LoginSystem1 struct {
	loggingIn      bool
	loggedIn       bool
	loginCountdown uint
}

func (c *LoginSystem1) stats() map[string]any {
	return map[string]any{
		"loggingIn":      c.loggingIn,
		"loggedIn":       c.loggedIn,
		"loginCountdown": c.loginCountdown,
	}
}

func (c *LoginSystem1) login(ctx app.Context) {
	c.loggingIn = true

	c.loginCountdown = 5
	ctx.Async(func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Context.Done():
				return
			case <-ticker.C:
				if c.loggedIn || c.loginCountdown == 0 {
					return
				}

				ctx.Dispatch(func(ctx app.Context) {
					c.loginCountdown--
				})
			}
		}
	})

	defer func() {
		c.loggingIn = false
	}()

	time.Sleep(5 * time.Second)
	blazar.SendSnackbarMessage(ctx, "snackbar-message", blazar.SnackbarMessage().Good().Text("Login complete"))

	c.loggedIn = true
}

func (c *LoginSystem1) logout(ctx app.Context) {
	_ = ctx
	c.loggedIn = false
}
