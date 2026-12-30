package migrations

import (
	"github.com/spark-ngyn/backend/database"
	"github.com/spark-ngyn/backend/database/entities"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261229000000_create_spklu_tables", Up20261229000000CreateSpkluTables, Down20261229000000CreateSpkluTables)
}

// Parents before children, so foreign keys can be created; dropped in reverse.
var spkluTables = []any{
	&entities.Province{},
	&entities.PriorityArea{},
	&entities.Region{},
	&entities.Poi{},
	&entities.Road{},
	&entities.Substation{},
	&entities.Feeder{},
	&entities.Candidate{},
	&entities.Station{},
	&entities.MonthlyMetric{},
	&entities.DataSnapshot{},
	&entities.ScoreWeight{},
	&entities.SimulationScenario{},
}

func Up20261229000000CreateSpkluTables(db *gorm.DB) error {
	return db.AutoMigrate(spkluTables...)
}

func Down20261229000000CreateSpkluTables(db *gorm.DB) error {
	for i := len(spkluTables) - 1; i >= 0; i-- {
		if err := db.Migrator().DropTable(spkluTables[i]); err != nil {
			return err
		}
	}
	return nil
}
