package url

import (
	"errors"
	"net/url"
	"strconv"

	"github.com/cespare/xxhash"
	"github.com/thomasbscj/shortener/adapter"
	"github.com/thomasbscj/shortener/repo"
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
        hash := xxhash.Sum64String(target)
        url, err := persistentRepository.Create(
		Url{Target: target, Shortened: strconv.FormatUint(hash, 10)})
        if err != nil {
                return "", err
        }
	return url.Shortened, nil
}

func RedirectToOriginalFromHash(hash string)(string, error) {
	url, err := persistentRepository.Get(hash)
	return url.Target, err
}