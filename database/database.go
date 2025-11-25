package database

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "log"
    "twilio/models"
)

var DB *gorm.DB

func Connect() {
    dsn := "host=localhost user=keerthanap password=yourpassword dbname=mydb port=5432 sslmode=disable"

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect:", err)
    }

    db.AutoMigrate(&models.ValueStore{})

    DB = db
}
