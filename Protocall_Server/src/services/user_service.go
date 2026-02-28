package services

import (
	"crimsomlabs.com/protocall_server/src/conn"
	"crimsomlabs.com/protocall_server/src/models/users"
)

var UserServiceInstance *UserService

func InitUserServiceInstance() {
	UserServiceInstance = NewUserService()
}

type UserService struct {
}

func NewUserService() *UserService {
	return &UserService{}
}

func (s *UserService) GetUserByToken(token string) (user *users.User, err error) {
	claims, err := JwtServiceInstance.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	var result *users.User

	userId := int64(claims["user_id"].(float64))
	conn.DbInstance.Where("id = ?", userId).Find(&result)

	return result, nil

}
