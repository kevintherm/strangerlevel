package commands

import (
	"context"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/models"
)

// AdminLink prints a link that makes whoever opens it an admin: their Google
// account once signed in, else that browser.
type AdminLink struct{}

func (*AdminLink) Name() string        { return "admin:link" }
func (*AdminLink) Description() string { return "Print a one-time link into the admin dashboard" }

func (*AdminLink) Run(ctx context.Context, c *console.Console) error {
	code, err := models.NewAdminLink(ctx)
	if err != nil {
		return err
	}
	c.Line(strings.TrimRight(config.From(ctx).App.URL, "/") + "/admin/claim/" + code)
	c.Info("Open it within 10 minutes, on the phone or computer you want to use. It works once.")

	return nil
}

// AdminClear takes the dashboard away from everyone.
type AdminClear struct{}

func (*AdminClear) Name() string        { return "admin:clear" }
func (*AdminClear) Description() string { return "Remove every admin and unused admin link" }

func (*AdminClear) Run(ctx context.Context, c *console.Console) error {
	if err := models.ClearAdmins(ctx); err != nil {
		return err
	}
	c.Info("Nobody can open the admin dashboard now.")

	return nil
}
