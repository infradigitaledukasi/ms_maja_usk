package models

type News struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"uniqueIndex"` // Cegah duplicate berdasarkan title
	Link        string
	PubDate     string
	Description string
	Thumbnail   string
}
