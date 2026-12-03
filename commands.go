package geocode

import (
	"context"
	"errors"
	"flag"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"github.com/devfaysal/laravel-bangladesh-geocode-go/migrations"
	"github.com/devfaysal/laravel-bangladesh-geocode-go/seeders"
)

type command struct {
	name        string
	description string
	action      func(context.Context) error
	force       bool
}

func (cmd *command) Name() string        { return cmd.name }
func (cmd *command) Description() string { return cmd.description }

func (cmd *command) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.force, "force", false, "Run without confirmation in production")
}

func (cmd *command) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env == config.Production && !cmd.force {
		ok, err := c.Confirm(ctx, "Update Bangladesh geocode data in production?", false)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("geocode import cancelled")
		}
	}
	if err := cmd.action(ctx); err != nil {
		return err
	}
	c.Success("Bangladesh geocode import complete.")
	return nil
}

func setup(ctx context.Context) error {
	migrator := db.Migrator{DB: db.From(ctx), Migrations: migrations.All}
	if _, err := migrator.Migrate(ctx); err != nil {
		return err
	}
	return seeders.BangladeshGeocode(ctx)
}
