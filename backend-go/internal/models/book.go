package models

import "time"

type Book struct {
	ID          string     `gorm:"primaryKey" json:"id"`
	Title       string     `gorm:"not null" json:"title" binding:"required"`
	ImageURL    string     `json:"image_url"`
	Description string     `gorm:""`
	PublishedAt time.Time  `gorm:"not null" json:"published_at"`
	Stock       int        `gorm:"not null;default:0" json:"stock"`
	AuthorID    string     `gorm:"not null" json:"author_id"`
	Author      Author     `json:"author"`
	Categories  []Category `gorm:"many2many:book_categories;" json:"categories"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
