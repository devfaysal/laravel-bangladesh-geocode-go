// Package geocode installs Bangladesh administrative and postal data in Laravel for Go.
package geocode

import (
	laravel "go.laravel.com"

	"github.com/devfaysal/laravel-bangladesh-geocode-go/migrations"
	"github.com/devfaysal/laravel-bangladesh-geocode-go/seeders"
)

type Package struct{}

func (Package) Register(app *laravel.Registrar) error {
	app.Migrations(migrations.All...)
	app.Seeders(
		laravel.Seeder{Name: "BangladeshGeocode:divisions", Run: seeders.Divisions},
		laravel.Seeder{Name: "BangladeshGeocode:districts", Run: seeders.Districts},
		laravel.Seeder{Name: "BangladeshGeocode:upazilas", Run: seeders.Upazilas},
		laravel.Seeder{Name: "BangladeshGeocode:unions", Run: seeders.Unions},
		laravel.Seeder{Name: "BangladeshGeocode:post_offices", Run: seeders.PostOffices},
	)
	app.Commands(
		&command{name: "BangladeshGeocode:setup", description: "Migrate and seed the Bangladesh geocode tables", action: setup},
		&command{name: "BangladeshGeocode:addnew", description: "Refresh the core Bangladesh geocode records", action: seeders.BangladeshGeocode},
		&command{name: "BangladeshGeocode:addpourashava", description: "Import municipalities into the unions table", action: seeders.Pourashavas},
	)
	return nil
}
