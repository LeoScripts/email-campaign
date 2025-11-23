package database

import (
	"email-campaign/internal/domain/campaign"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	user     = "postgres"
	password = "123456"
	dbname   = "email_campaign"
	port     = "5432"
)

func NewPostgres() *gorm.DB {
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
