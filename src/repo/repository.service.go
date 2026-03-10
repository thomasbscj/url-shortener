package repo

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var db *gorm.DB

func InitRepository(){
	err := godotenv.Load(".env")
	if err != nil {
		log.Print("Could not load .env in module repository")
	}
        dburl := os.Getenv("DB_URL")
	db, err = gorm.Open(postgres.Open(dburl), &gorm.Config{
	        NamingStrategy: schema.NamingStrategy{},
	        NowFunc: func() time.Time {
	                return time.Now().UTC()
	        },
					TranslateError: true,
	        QueryFields:            true,
	        SkipDefaultTransaction: true,
	})
        if err != nil {
                log.Panic("Could not open database")
                panic(1)
        }
	log.Print("Database is ready \n")
}

func GetDatabase() *gorm.DB {
        return db
}