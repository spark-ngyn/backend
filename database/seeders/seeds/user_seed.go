package seeds

import (
	"errors"
	"os"

	"github.com/spark-ngyn/backend/database/entities"
	"github.com/spark-ngyn/backend/pkg/constants"
	"gorm.io/gorm"
)

// AdminSeeder creates the first admin from ADMIN_EMAIL and ADMIN_PASSWORD. An account that
// already exists is left alone, so seeding again never resets its password.
func AdminSeeder(db *gorm.DB) error {
	email, password := os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD")
	if email == "" || len(password) < 8 {
		return errors.New("set ADMIN_EMAIL and ADMIN_PASSWORD (at least 8 characters) before seeding")
	}

	var count int64
	if err := db.Model(&entities.User{}).Where("email = ?", email).Count(&count).Error; err != nil || count > 0 {
		return err
	}
	return db.Create(&entities.User{
		Name:       "Admin SPARK",
		Email:      email,
		Password:   password,
		Role:       constants.ENUM_ROLE_ADMIN,
		IsVerified: true,
	}).Error
}
