# Bangladesh Geocode for Laravel for Go

Use Bangladesh’s divisions, districts, upazilas, unions, and post offices in a Laravel for Go application. The module embeds the same datasets as the Rust port, including English and Bangla names, website addresses, district coordinates where available, and four-digit postal codes.

## Installation

The package targets Go 1.27 and Laravel for Go v0.1.0. Install it from your application directory.

```sh
go get github.com/devfaysal/laravel-bangladesh-geocode-go@latest
```

In your application's `bootstrap/app.go`, import `github.com/devfaysal/laravel-bangladesh-geocode-go` as `geocode` and add the package to your existing `laravel.Options`.

```go
Packages: []laravel.Package{geocode.Package{}},
```

Configure the application's database, then run setup from the application root. Setup runs the five geocode migrations and imports the core records in one data transaction.

```sh
go run . BangladeshGeocode:setup
```

## Commands

| Command | Effect |
| --- | --- |
| `BangladeshGeocode:setup` | Create missing geocode tables through Laravel’s migration system, then seed them. |
| `BangladeshGeocode:addnew` | Restore missing core records and refresh bundled fields by ID after setup. |
| `BangladeshGeocode:addpourashava` | Import 330 optional municipalities into the unions table after setup. |

Reruns preserve custom rows at other IDs. The commands use the default connection and accept `--force` for unattended production imports. The host application's `migrate` command also includes the package migrations.

## Models

| Model | Core rows | Relationships |
| --- | ---: | --- |
| Division | 8 | Districts |
| District | 64 | Division, Upazilas, PostOffices |
| Upazila | 495 | District, Unions |
| Union | 4,548 | Upazila |
| PostOffice | 1,357 | District |

Query the package’s models from a handler, job, or command using the application context.

```go
import (
    "context"

    "github.com/devfaysal/laravel-bangladesh-geocode-go/models"
    "go.laravel.com/model"
)

func districtsOfDhaka(ctx context.Context) ([]models.District, error) {
    division, err := model.Query[models.Division]().WhereEq("name", "Dhaka").First(ctx)
    if err != nil {
        return nil, err
    }
    return model.Related[models.District](&division, "districts").OrderBy("name").Get(ctx)
}
```

Post offices belong to districts. Each office keeps its own thana name and a string postal code. The optional municipalities appear alongside regular unions in the upazila's `unions` relationship.

To refresh one table after setup, run a named seeder, for example `go run . db:seed BangladeshGeocode:post_offices`. The other registered seeder suffixes are `divisions`, `districts`, `upazilas`, and `unions`. Application code can also call the functions in the module's `seeders` package directly.

## Tests and data source

Run `go test ./...` from this module. The package tests use isolated SQLite files.

The bundled data comes from Faysal Ahamed’s PHP package and preserves the IDs and text distributed with the Rust port. Nuhil Mehdy supplied the original division, district, and upazila data. [PHP snapshot](https://github.com/devfaysal/laravel-bangladesh-geocode/tree/29259425d39468d8cb434e647af707541762dd60) · [Rust snapshot](https://github.com/devfaysal/laravel-bangladesh-geocode-rust/tree/f394f8aa5734cea2339878ef2c938308e6f80769) · [Original dataset](https://github.com/nuhil/bangladesh-geocode)

[MIT license](LICENSE.md)
