package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"crud-implantacoes/models"
)

var DB *gorm.DB

func Connect() {

	db, err := gorm.Open(sqlite.Open("implantacoes.db"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	DB = db

	db.AutoMigrate(
		&models.Implantacao{},
	)
}
