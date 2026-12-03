package seeders

import (
	"context"
	"embed"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"

	"go.laravel.com/db"
)

//go:embed data/*.json
var data embed.FS

func BangladeshGeocode(ctx context.Context) error {
	return seed(ctx, "divisions", "districts", "upazilas", "unions", "post_offices")
}

func Divisions(ctx context.Context) error   { return seed(ctx, "divisions") }
func Districts(ctx context.Context) error   { return seed(ctx, "districts") }
func Upazilas(ctx context.Context) error    { return seed(ctx, "upazilas") }
func Unions(ctx context.Context) error      { return seed(ctx, "unions") }
func PostOffices(ctx context.Context) error { return seed(ctx, "post_offices") }
func Pourashavas(ctx context.Context) error { return seed(ctx, "pourashavas") }

func seed(ctx context.Context, datasets ...string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, dataset := range datasets {
			if err := importRows(ctx, dataset); err != nil {
				return fmt.Errorf("import %s: %w", dataset, err)
			}
		}
		return nil
	})
}

func importRows(ctx context.Context, dataset string) error {
	contents, err := data.ReadFile("data/" + dataset + ".json")
	if err != nil {
		return err
	}
	var rows []db.Values
	if err := json.Unmarshal(contents, &rows); err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("empty dataset")
	}

	table := dataset
	if dataset == "pourashavas" {
		table = "unions"
	}
	columns := slices.DeleteFunc(slices.Sorted(maps.Keys(rows[0])), func(column string) bool { return column == "id" })
	for batch := range slices.Chunk(rows, 100) {
		if _, err := db.Table(table).Upsert(ctx, batch, []string{"id"}, columns); err != nil {
			return err
		}
	}
	return nil
}
