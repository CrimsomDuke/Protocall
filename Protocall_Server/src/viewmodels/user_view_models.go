package viewmodels

import (
	"crimsomlabs.com/protocall_server/src/models/users"
	"time"
)

type UserViewModel struct {
	ID         int64      `json:"id"`
	Username   string     `json:"username"`
	FirstName  string     `json:"first_name"`
	LastName   string     `json:"last_name"`
	Email      string     `json:"email"`
	LastOnline *time.Time `json:"last_online"`
}

func NewUserViewModel(user *users.User) *UserViewModel {
	return &UserViewModel{
		ID:         user.ID,
		Username:   user.Username,
		FirstName:  user.Firstname,
		LastName:   user.Lastname,
		Email:      user.Email,
		LastOnline: user.LastOnline,
	}
}
