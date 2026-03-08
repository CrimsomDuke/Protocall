package users

import (
	"log"
	"net/http"
	"strconv"

	"crimsomlabs.com/protocall_server/src/conn"
	"crimsomlabs.com/protocall_server/src/middlewares"
	"crimsomlabs.com/protocall_server/src/models/users"
	"crimsomlabs.com/protocall_server/src/services"
	"crimsomlabs.com/protocall_server/src/shared/wrappers"
	"crimsomlabs.com/protocall_server/src/viewmodels"
	"github.com/gin-gonic/gin"
)

type UserController struct {
}

func NewUserController() *UserController {
	return &UserController{}
}

func (u *UserController) Init(g *gin.RouterGroup) {
	userGroup := g.Group("/users")
	userGroup.GET("/me/contacts", u.GetMyContacts, middlewares.AuthMiddleware())
	userGroup.POST("/me/contacts", u.CreateFriendship, middlewares.AuthMiddleware())
	userGroup.DELETE("/me/contacts/:id", u.DeleteFriendship, middlewares.AuthMiddleware())
	userGroup.GET("/friendships/:id", u.GetFriendshipById, middlewares.AuthMiddleware())
	userGroup.GET("/:id", u.GetById, middlewares.AuthMiddleware())
}

func (u *UserController) GetMyContacts(c *gin.Context) {
	var pagedResult = wrappers.PagedResult[viewmodels.UserViewModel]{}
	token := c.Request.Header.Get("Authorization")
	token = token[len("Bearer "):]

	user, _ := services.UserServiceInstance.GetUserByToken(token)
	if user == nil {
		pagedResult.Success = false
		pagedResult.ErrorMessage = "User not found or unauthorized"
		c.JSON(http.StatusUnauthorized, pagedResult)
		return
	}

	pageStr := c.Query("page")
	limitStr := c.Query("limit")

	page, err := strconv.ParseInt(pageStr, 10, 64)
	if err != nil || page < 1 || page > 100 {
		page = 1
	}
	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	var friendships []users.Friendship = []users.Friendship{}
	var totalItems int64

	err = conn.DbInstance.Model(&users.Friendship{}).
		Where("user_id = ? OR friend_id = ?", user.ID, user.ID).
		Count(&totalItems).
		Offset(int((page - 1) * limit)).
		Limit(int(limit)).
		Find(&friendships).Error

	if err != nil {
		pagedResult.Success = false
		pagedResult.ErrorMessage = "Error fetching contacts"
		c.JSON(http.StatusInternalServerError, pagedResult)
		return
	}

	for i := range friendships {
		conn.DbInstance.Model(&users.User{}).Where("id = ?", friendships[i].FriendID).First(&friendships[i].Friend)
		conn.DbInstance.Model(&users.User{}).Where("id = ?", friendships[i].UserID).First(&friendships[i].User)
	}

	var friendsVmList []viewmodels.UserViewModel
	for _, friendship := range friendships {
		var friend users.User
		if friendship.Friend.ID != 0 && friendship.Friend.ID != user.ID {
			friend = friendship.Friend
		}
		if friendship.User.ID != 0 && friendship.User.ID != user.ID {
			friend = friendship.User
		}
		friendsVmList = append(friendsVmList, *viewmodels.NewUserViewModel(&friend))
	}

	pagedResult.Success = true
	pagedResult.Items = friendsVmList
	pagedResult.TotalItems = int32(totalItems)
	pagedResult.CurrentPage = int32(page)
	pagedResult.PageSize = int32(limit)
	pagedResult.TotalPages = int32((totalItems + limit - 1) / limit)
	pagedResult.ErrorMessage = ""

	c.JSON(http.StatusOK, pagedResult)
}

func (u *UserController) CreateFriendship(c *gin.Context) {
	var result = wrappers.BaseResult[users.Friendship]{}
	token := c.Request.Header.Get("Authorization")
	token = token[len("Bearer "):]

	currentUser, err := services.UserServiceInstance.GetUserByToken(token)
	if currentUser == nil || err != nil {
		result.Success = false
		result.ErrorMessage = "User not found or unauthorized"
		log.Println(err.Error())
		c.JSON(http.StatusUnauthorized, result)
		return
	}

	log.Println(currentUser)

	var request struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		result.Success = false
		result.ErrorMessage = "Invalid request payload"
		c.JSON(http.StatusBadRequest, result)
		return
	}

	var friend users.User
	err = conn.DbInstance.Where("email = ?", request.Email).First(&friend).Error
	if err != nil {
		result.Success = false
		result.ErrorMessage = "User with the given email not found"
		c.JSON(http.StatusNotFound, result)
		return
	}

	var friendshipExists *users.Friendship
	err = conn.DbInstance.Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)", currentUser.ID, friend.ID, friend.ID, currentUser.ID).First(&friendshipExists).Error

	log.Println("La amistad: ", friendshipExists)
	log.Println(err)
	//validate if friendship already exists
	if err == nil && friendshipExists.ID != 0 {
		result.Success = false
		result.ErrorMessage = "Friendship already exists"
		c.JSON(http.StatusBadRequest, result)
		return
	}

	friendship := users.Friendship{
		UserID:   currentUser.ID,
		FriendID: friend.ID,
		User:     *currentUser,
		Friend:   friend,
	}

	if err := conn.DbInstance.Create(&friendship).Error; err != nil {
		result.Success = false
		result.ErrorMessage = "Failed to create friendship"
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, result)
		return
	}

	result.Success = true
	result.Result = friendship
	c.JSON(http.StatusCreated, result)
}

func (u *UserController) GetById(c *gin.Context) {
	var result = wrappers.BaseResult[users.User]{}
	id := c.Param("id")

	var user users.User
	err := conn.DbInstance.Where("id = ?", id).First(&user).Error
	if err != nil {
		result.Success = false
		result.ErrorMessage = "User not found"
		c.JSON(http.StatusNotFound, result)
		return
	}

	result.Success = true
	result.Result = user
	c.JSON(http.StatusOK, result)
}

func (u *UserController) GetFriendshipById(c *gin.Context) {
	var result = wrappers.BaseResult[users.Friendship]{}
	id := c.Param("id")

	var friendship users.Friendship
	err := conn.DbInstance.Preload("User").
		Preload("Friend").
		Where("id = ?", id).First(&friendship).Error
	if err != nil {
		result.Success = false
		result.ErrorMessage = "Friendship not found"
		c.JSON(http.StatusNotFound, result)
		return
	}

	result.Success = true
	result.Result = friendship
	c.JSON(http.StatusOK, result)
}

func (u *UserController) DeleteFriendship(c *gin.Context) {
	var result = wrappers.BaseResult[bool]{}
	token := c.Request.Header.Get("Authorization")
	token = token[len("Bearer "):]

	currentUser, _ := services.UserServiceInstance.GetUserByToken(token)
	if currentUser == nil {
		result.Success = false
		result.ErrorMessage = "User not found or unauthorized"
		c.JSON(http.StatusUnauthorized, result)
		return
	}

	friendshipID := c.Param("id")

	var friendship users.Friendship
	err := conn.DbInstance.Where("id = ? AND (user_id = ? OR friend_id = ?)", friendshipID, currentUser.ID, currentUser.ID).
		First(&friendship).Error
	if err != nil {
		result.Success = false
		result.ErrorMessage = "Friendship not found"
		c.JSON(http.StatusNotFound, result)
		return
	}

	if err := conn.DbInstance.Delete(&friendship).Error; err != nil {
		result.Success = false
		result.ErrorMessage = "Failed to delete friendship"
		c.JSON(http.StatusInternalServerError, result)
		return
	}

	result.Success = true
	result.Result = true
	c.JSON(http.StatusOK, result)
}
