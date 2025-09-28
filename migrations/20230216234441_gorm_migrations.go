package migrations

import (
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

var db *gorm.DB

func init() {
	injector, err := config.SetupDependencies(false)
	if err != nil {
		fmt.Printf("Error setting up dependencies: %v\n", err)
		return
	}
	db2, _ := config.SetupDB(injector)
	db = db2
	goose.AddMigration(upGormMigrations, downGormMigrations)
}

func upGormMigrations(_ *sql.Tx) error {
	fmt.Println("Creating GORM tables")
	if err := db.AutoMigrate(&models.ScanPass{}); err != nil {
		return err
	}
	if err := db.AutoMigrate(&models.ImageFile{}); err != nil {
		return err
	}
	if err := db.AutoMigrate(&models.PotentialMatch{}); err != nil {
		return err
	}
	if err := db.AutoMigrate(&models.AppSettings{}); err != nil {
		return err
	}
	return nil
}

func downGormMigrations(_ *sql.Tx) error {
	fmt.Println("Dropping GORM tables")
	if err := db.Migrator().DropTable(&models.ScanPass{}); err != nil {
		return err
	}

	if err := db.Migrator().DropTable(&models.ImageFile{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&models.PotentialMatch{}); err != nil {
		return err
	}

	if err := db.Migrator().DropTable(&models.AppSettings{}); err != nil {
		return err
	}

	return nil
}
