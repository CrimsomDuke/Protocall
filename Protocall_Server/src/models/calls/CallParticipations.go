package calls

import "crimsomlabs.com/protocall_server/src/models/users"

type CallParticipation struct {
	ID     int64      `json:"id";gorm:"primaryKey;autoIncrement"`
	UserID int64      `json:"user_id";gorm:"index;foreignKey:UserID;references:ID"`
	CallID int64      `json:"call_id";gorm:"index;foreignKey:CallID;references:ID"`
	User   users.User `json:"user";gorm:"foreignKey:UserID;references:ID"`
	Call   Call       `json:"call";gorm:"foreignKey:CallID;references:ID"`
}
