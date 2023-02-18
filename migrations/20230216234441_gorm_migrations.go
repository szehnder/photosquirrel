package migrations

import (
	"database/sql"
	"github.com/pressly/goose/v3"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

var db *gorm.DB

func init() {
	conf, _ := config.LoadConfig()
	db2, _ := config.SetupDB(conf)
	db = db2
	goose.AddMigration(upGormMigrations, downGormMigrations)
}

func upGormMigrations(_ *sql.Tx) error {
	return db.AutoMigrate(
		&models.ScanPass{},
		&models.ImageFile{},
		&models.PotentialMatch{})
}

func downGormMigrations(_ *sql.Tx) error {
	if err := db.Migrator().DropTable(&models.ScanPass{}); err != nil {
		return err
	}

	if err := db.Migrator().DropTable(&models.ImageFile{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&models.PotentialMatch{}); err != nil {
		return err
	}

	return nil
}
