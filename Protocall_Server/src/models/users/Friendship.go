package users

type Friendship struct {
	ID       int64 `json:"id";gorm:"primaryKey;autoIncrement"`
	UserID   int64 `json:"user_id";gorm:"index;foreignKey:UserID;references:ID"`
	User     User  `json:"user";gorm:"foreignKey:UserID;references:ID"`
	FriendID int64 `json:"friend_id";gorm:"index;foreignKey:FriendID;references:ID"`
	Friend   User  `json:"friend";gorm:"foreignKey:FriendID;references:ID"`
}
