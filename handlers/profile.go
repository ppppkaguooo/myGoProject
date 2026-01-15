package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"example/hello/database"
	"example/hello/models"
)

func GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := strconv.ParseUint(userID.(string), 10, 32)

	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}
