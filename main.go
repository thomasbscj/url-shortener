package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/thomasbscj/shortener/src/cache"
	"github.com/thomasbscj/shortener/src/migrator"
	"github.com/thomasbscj/shortener/src/repo"
	"github.com/thomasbscj/shortener/src/url"
	"gorm.io/gorm"
)

var (
	PORT string
)

func main() {
	r := gin.New()

	r.POST("/url", func(ctx *gin.Context) {
                toCreateUrl := url.UrlDto{}
                err := ctx.ShouldBindJSON(&toCreateUrl)
                if err != nil {
                        ctx.JSON(400, "Not valid request")
                }
                hash, err := url.NewShortUrl(toCreateUrl.Target)
                if err != nil {
                        if err.Error() == "400"{
                                ctx.Status(400)
                                return
                        }
                        ctx.Status(500)
                        return
                }
                urlHash := "/" + hash
                ctx.JSON(201, gin.H{"url" : urlHash})
	})

	r.GET("/:ourl", func(ctx *gin.Context) {
		target, err := url.RedirectToOriginalFromHash(ctx.Param("ourl"))
		if err != nil {
                var code int
                        if err == gorm.ErrRecordNotFound {
                                code = 404
                        }else{
                                code =  500
                        }
                ctx.Status(code)
		return 
		}
		ctx.Redirect(302, target)
	})
	err := r.Run(":" + PORT)
	if err != nil {
		log.Fatal("could not start webserver")
	}
}

func init() {
	err := godotenv.Load(".env")
	if err != nil {
		panic(1)
	}
	PORT = os.Getenv("PORT")
        repo.InitRepository()
        migrator.Migrate()
        url.InitURL()
				cache.InitRedis()
}
