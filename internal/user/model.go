package user

import "time"

type User struct {
	ID        uint64 `gorm:"primaryKey;autoIncrement"`
	Name      string `gorm:"not null"`
	Email     string `gorm:"uniqueIndex;not null"`
	Age       uint32 `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
