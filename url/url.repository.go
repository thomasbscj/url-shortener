package url

import "gorm.io/gorm"

type urlPersistentRepository struct {
	db *gorm.DB
}


func NewUrlPersistentRepository(db *gorm.DB) *urlPersistentRepository {
	return &urlPersistentRepository{db: db}
}

func (r urlPersistentRepository) Get(hash string) (Url, error) {
	var url Url
	err := r.db.Model(&Url{}).Where("shortened = ?", hash).First(&url).Error
	return url, err
}

func (r urlPersistentRepository) Create(url Url) (Url, error) {
	err := r.db.Create(&url).Error
	return url, err
}
