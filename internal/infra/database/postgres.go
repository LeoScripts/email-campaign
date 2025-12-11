package database

import (
	"email-campaign/internal/domain/campaign"
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres() *gorm.DB {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=%s", user, password, dbname, port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("fail databse")
	}

	// executando as migrations
	db.AutoMigrate(&campaign.Campaign{}, &campaign.Contact{}) //somente dess forma fara os relacionamentos
	//db.AutoMigrate(&campaign.Campaign{}) //tambem funcio mas nao traz relacionamentos
	//db.AutoMigrate( &campaign.Contact{})

	return db
}
