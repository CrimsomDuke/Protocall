package users

import "time"

type User struct {
	ID           int64        `json:"id";gorm:"primaryKey;autoIncrement"`
	Firstname    string       `json:"firstname";gorm:"maxsize:320"`
	Lastname     string       `json:"lastname";gorm:"maxsize:320"`
	Email        string       `json:"email";gorm:"unique;maxsize:320"`
	Username     string       `json:"username";gorm:"unique;maxsize:100"`
	PasswordHash string       `json:"passwordHash";gorm:"maxsize:255"`
	CreatedAt    time.Time    `json:"created_at";gorm:"autoCreateTime"`
	LastOnline   *time.Time   `json:"last_online";gorm:"autoUpdateTime"`
	Friendships  []Friendship `json:"friendships";gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
