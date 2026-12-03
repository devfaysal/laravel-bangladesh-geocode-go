package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var All = []db.Migration{
	{Name: "2019_11_27_040657_create_divisions_table", Run: createDivisions},
	{Name: "2019_11_27_040723_create_districts_table", Run: createDistricts},
	{Name: "2019_11_27_040803_create_upazilas_table", Run: createUpazilas},
	{Name: "2021_09_13_035432_create_unions_table", Run: createUnions},
	{Name: "2026_08_16_000000_create_post_offices_table", Run: createPostOffices},
}

func createDivisions(ctx context.Context) error {
	return schema.Create(ctx, "divisions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("bn_name").Nullable()
		table.String("url").Nullable()
		table.Timestamps()
	})
}

func createDistricts(ctx context.Context) error {
	return schema.Create(ctx, "districts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("division_id").Index()
		table.String("name")
		table.String("bn_name").Nullable()
		table.String("lat").Nullable()
		table.String("lon").Nullable()
		table.String("url").Nullable()
		table.Timestamps()
	})
}

func createUpazilas(ctx context.Context) error {
	return schema.Create(ctx, "upazilas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("district_id").Index()
		table.String("name")
		table.String("bn_name").Nullable()
		table.String("url").Nullable()
		table.Timestamps()
	})
}

func createUnions(ctx context.Context) error {
	return schema.Create(ctx, "unions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("upazila_id").Index()
		table.String("name")
		table.String("bn_name").Nullable()
		table.String("url").Nullable()
		table.Timestamps()
	})
}

func createPostOffices(ctx context.Context) error {
	return schema.Create(ctx, "post_offices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("district_id").Index()
		table.String("thana")
		table.String("thana_bn")
		table.String("name")
		table.String("bn_name")
		table.String("post_code")
		table.Timestamps()
	})
}
