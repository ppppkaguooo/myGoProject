package handlers

// HTTP 请求处理
import (
	"net/http"

	"example/hello/database"
	"example/hello/models"

	"github.com/gin-gonic/gin"
)

// 入参定义
type RegisterInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func Register(c *gin.Context) {
	var input RegisterInput
	// 绑定JSON入参到input结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var existingUser models.User

	if database.DB.Where("email = ?", input.Email).First(&existingUser).Error == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already exists"})
		return
	}
	// 创建新用户
	newUser := models.User{
		Name:  input.Name,
		Email: input.Email,
	}
	// 加密密码
	err := newUser.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not hash password"})
		return
	}
	// 保存用户到数据库
	database.DB.Create(&newUser)

	// 返回注册成功的响应
	c.JSON(http.StatusCreated, gin.H{
		"message": "Registration successful",
		"user": gin.H{
			"id":    newUser.ID,
			"name":  newUser.Name,
			"email": newUser.Email,
		},
	})
}
