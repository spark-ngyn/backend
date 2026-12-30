package seeds

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spark-ngyn/backend/database/entities"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const seedDir = "./database/seeders/json/"

// SpkluSeeder loads the planning data. Existing rows are updated, so an edited JSON file can
// be seeded again.
func SpkluSeeder(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// Parents before children, because of the foreign keys
		steps := []func() error{
			func() error { return upsert[entities.Province](tx, "provinces") },
			func() error { return upsert[entities.PriorityArea](tx, "priority_areas") },
			func() error { return upsert[entities.Region](tx, "regions") },
			func() error { return upsert[entities.Poi](tx, "pois") },
			func() error { return upsert[entities.Road](tx, "roads") },
			func() error { return upsert[entities.Substation](tx, "substations") },
			func() error { return upsert[entities.Feeder](tx, "feeders") },
			func() error { return upsert[entities.Candidate](tx, "candidates") },
			func() error { return upsert[entities.Station](tx, "stations") },
			func() error { return upsert[entities.MonthlyMetric](tx, "monthly_metrics") },
			func() error { return upsert[entities.DataSnapshot](tx, "data_snapshots") },
		}
		for _, step := range steps {
			if err := step(); err != nil {
				return err
			}
		}
		return nil
	})
}

func upsert[T any](db *gorm.DB, name string) error {
	raw, err := os.ReadFile(seedDir + name + ".json")
	if err != nil {
		return err
	}
	var rows []T
	if err := json.Unmarshal(raw, &rows); err != nil {
		return fmt.Errorf("%s.json: %w", name, err)
	}
	if err := db.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(rows, 100).Error; err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
