package geocode_test

import (
	"path/filepath"
	"testing"

	"github.com/devfaysal/laravel-bangladesh-geocode-go"
	"github.com/devfaysal/laravel-bangladesh-geocode-go/models"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
)

func newApp(t *testing.T, env string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{geocode.Package{}}}, laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite:" + filepath.Join(t.TempDir(), "geocode.sqlite"),
		"APP_ENV":      env,
	}))
}

func TestSetupLoadsHierarchyAndPostalData(t *testing.T) {
	app := newApp(t, "testing")
	app.Command("BangladeshGeocode:setup").AssertSuccessful()
	for table, count := range map[string]int{"divisions": 8, "districts": 64, "upazilas": 495, "unions": 4548, "post_offices": 1357} {
		app.AssertDatabaseCount(table, count)
	}
	ctx := app.Context()
	union, err := model.Query[models.Union]().With("upazila.district.division").Find(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if union.Name != "Subil" || union.Upazila.Name != "Debidwar" || union.Upazila.District.Name != "Comilla" || *union.Upazila.District.Division.BnName != "চট্টগ্রাম" {
		t.Fatal("unexpected address hierarchy for Subil")
	}
	office, err := model.Query[models.PostOffice]().With("district").Find(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if office.PostCode != "1360" || office.District.Name != "Dhaka" {
		t.Fatalf("unexpected post office: %+v", office)
	}
	offices, err := model.Related[models.PostOffice](office.District, "post_offices").Count(ctx)
	if err != nil || offices == 0 {
		t.Fatalf("post offices for Dhaka: %d, %v", offices, err)
	}
}

func TestRefreshPreservesCustomRowsAndOptionalMunicipalities(t *testing.T) {
	app := newApp(t, "testing")
	app.Command("BangladeshGeocode:setup").AssertSuccessful()
	ctx := app.Context()
	if err := db.Table("unions").Insert(ctx, db.Values{"id": 9000, "upazila_id": 1, "name": "Custom"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("post_offices").WhereEq("id", 1).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("districts").WhereEq("id", 1).Update(ctx, db.Values{"name": "Old name"}); err != nil {
		t.Fatal(err)
	}
	app.Command("BangladeshGeocode:addpourashava").AssertSuccessful()
	app.Command("BangladeshGeocode:addpourashava").AssertSuccessful()
	app.Command("BangladeshGeocode:addnew").AssertSuccessful()
	app.Command("BangladeshGeocode:setup").AssertSuccessful()
	app.AssertDatabaseHas("post_offices", db.Values{"id": 1, "post_code": "1360"})
	app.AssertDatabaseHas("districts", db.Values{"id": 1, "name": "Comilla"})
	app.AssertDatabaseHas("unions", db.Values{"id": 9000, "name": "Custom"})
	app.AssertDatabaseHas("unions", db.Values{"id": 5001, "name": "Chandina Pourashava"})
	app.AssertDatabaseCount("unions", 4879)
}

func TestFailedImportRollsBackAndCanBeRetried(t *testing.T) {
	app := newApp(t, "testing")
	app.Command("migrate").AssertSuccessful()
	ctx := app.Context()
	if _, err := db.Exec(ctx, "CREATE TRIGGER reject_import BEFORE INSERT ON post_offices BEGIN SELECT RAISE(ABORT, 'reject import'); END"); err != nil {
		t.Fatal(err)
	}
	app.Command("BangladeshGeocode:addnew").AssertFailed()
	app.AssertDatabaseCount("divisions", 0)
	if _, err := db.Exec(ctx, "DROP TRIGGER reject_import"); err != nil {
		t.Fatal(err)
	}
	app.Command("BangladeshGeocode:addnew").AssertSuccessful()
	app.AssertDatabaseCount("post_offices", 1357)
}

func TestProductionImportsRequireConfirmation(t *testing.T) {
	app := newApp(t, "production")
	for _, command := range []string{"setup", "addnew", "addpourashava"} {
		app.Command("BangladeshGeocode:" + command).AssertFailed().AssertErrorOutputContains("cancelled")
	}
	app.Command("BangladeshGeocode:setup --force").AssertSuccessful()
}

func TestPostalSeederOnlyRefreshesPostOffices(t *testing.T) {
	app := newApp(t, "testing")
	app.Command("BangladeshGeocode:setup").AssertSuccessful()
	ctx := app.Context()
	if _, err := db.Table("districts").WhereEq("id", 47).Update(ctx, db.Values{"name": "Local name"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("post_offices").WhereEq("id", 1).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	app.Command("db:seed BangladeshGeocode:post_offices").AssertSuccessful()
	app.AssertDatabaseHas("districts", db.Values{"id": 47, "name": "Local name"})
	app.AssertDatabaseHas("post_offices", db.Values{"id": 1, "post_code": "1360"})
}
