package models

import (
	"time"

	"github.com/google/uuid"
)

// Todo represents a todo item in the database
type Todo struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Title     string    `gorm:"type:varchar(500);not null"`
	Completed bool      `gorm:"default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
