package migrator

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/thomasbscj/shortener/src/repo"
	"github.com/thomasbscj/shortener/src/url"
)

func Migrate() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Print("Could not load .env in module migrator")
	}
	migrate := os.Getenv("MIGRATE_Y_N")
	if migrate == "Y" || migrate == "y" {
		repo.GetDatabase().AutoMigrate(url.Url{})
		log.Print("Success in Migration \n")
	} else {
		log.Print("Did not migrate \n")
	}

}
