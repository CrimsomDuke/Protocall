package pojos

type RegisterViewModel struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	FistName string `json:"first_name" binding:"required"`
	LastName string `json:"last_name" binding:"required"`
}
