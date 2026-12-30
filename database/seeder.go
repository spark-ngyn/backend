package database

import (
	"github.com/spark-ngyn/backend/database/seeders/seeds"
	"gorm.io/gorm"
)

func Seeder(db *gorm.DB) error {
	if err := seeds.AdminSeeder(db); err != nil {
		return err
	}
	return seeds.SpkluSeeder(db)
}
