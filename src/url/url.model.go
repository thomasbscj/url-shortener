package url

import (
	"gorm.io/gorm"
)

type UrlDto struct {
	Target string `validate:"required" json:"url"`
}

type Url struct {
	gorm.Model
	Shortened string `gorm:"not null;uniqueIndex" json:"shortened"`
	Target    string `gorm:"not null" json:"target"`
}
