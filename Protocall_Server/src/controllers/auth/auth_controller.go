package auth

import (
	"crimsomlabs.com/protocall_server/src/middlewares"
	"crimsomlabs.com/protocall_server/src/viewmodels"
	"errors"
	"fmt"
	"net/http"
	"time"

	"crimsomlabs.com/protocall_server/src/conn"
	"crimsomlabs.com/protocall_server/src/models/users"
	"crimsomlabs.com/protocall_server/src/services"
	"crimsomlabs.com/protocall_server/src/shared/pojos"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthController struct {
}

func NewAuthController() *AuthController {
	return &AuthController{}
}

func (ac *AuthController) Init(g *gin.RouterGroup) {
	authGroup := g.Group("/auth")
	authGroup.POST("/login", ac.Login)
	authGroup.POST("/register", ac.Register)
	authGroup.GET("/me", ac.GetMe, middlewares.AuthMiddleware())
}

// Login godoc
// @Summary      Logs in a user
// @Router 	 /auth/login [post]
func (ac *AuthController) Login(c *gin.Context) {
	var loginVM pojos.LoginViewModel
	if err := c.ShouldBindJSON(&loginVM); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user users.User

	result := conn.DbInstance.Where("username = ?", loginVM.Username).First(&user)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}

	// Bcrypt check stays the same
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(loginVM.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	token, err := services.JwtServiceInstance.GenerateToken(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, pojos.TokenObject{Token: token})
}

// Register godoc
// @Summary     Register in a user
// @Accept       json
// @Param 		request body	src.shared.pojos.register_view_model.RegisterViewModel true "RegisterViewModel"
// @Router 	 	/api/auth/register [post]
func (ac *AuthController) Register(c *gin.Context) {
	var registerVM pojos.RegisterViewModel
	if err := c.ShouldBindJSON(&registerVM); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(registerVM.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	var existingUser users.User
	err = conn.DbInstance.
		Where("username = ? OR Email = ?", registerVM.Username, registerVM.Email).
		First(&existingUser).Error

	if err == nil && existingUser.ID != 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username or email already exists"})
		return
	}

	user := users.User{
		Username:     registerVM.Username,
		Email:        registerVM.Email,
		PasswordHash: string(hashedPassword),
		Firstname:    registerVM.FistName,
		Lastname:     registerVM.LastName,
		CreatedAt:    time.Now(),
	}

	if err := conn.DbInstance.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	token, err := services.JwtServiceInstance.GenerateToken(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, pojos.TokenObject{Token: token})

}

func (ac *AuthController) GetMe(c *gin.Context) {
	token := c.Request.Header.Get("Authorization")
	token = token[len("Bearer "):]

	fmt.Println(token)

	claims, err := services.JwtServiceInstance.ValidateToken(token)
	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userId := claims["user_id"].(float64) // JWT claims are typically float64
	userID := int64(userId)

	var user users.User
	if err := conn.DbInstance.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
		return
	}

	var userVm = viewmodels.NewUserViewModel(&user)

	c.JSON(http.StatusOK, userVm)
}
