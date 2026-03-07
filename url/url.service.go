package url

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/cespare/xxhash"
	"github.com/thomasbscj/shortener/adapter"
	"github.com/thomasbscj/shortener/cache"
	"github.com/thomasbscj/shortener/repo"
	"gorm.io/gorm"
)

var persistentRepository adapter.Repository[Url]


func InitURL(){
	persistentRepository = NewUrlPersistentRepository(repo.GetDatabase())
        //persistentRepository = NewUrlMockRepository()
}

func NewShortUrl(target string)(string, error) {
	_, err := url.ParseRequestURI(target)
	if err != nil {
		return "", errors.New("400")
	}
        hash := generateHash(target)
        url, err := persistentRepository.Create(
		Url{Target: target, Shortened: hash})
        if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
                        return hash, nil
                }
                fmt.Printf("error: %#v\n", err)
                return "", err
        }
	return url.Shortened, nil
}

func RedirectToOriginalFromHash(hash string)(string, error) {
	url, err := cache.GetFromCache[Url](hash)
	if err != nil {
		url, err = persistentRepository.Get(hash)
	}
        go cache.SetCache(hash, url)
	return url.Target, err
}

func generateHash(value string) string{
        return strconv.FormatUint(xxhash.Sum64String(value), 10)
}