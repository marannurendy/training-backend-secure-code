package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Ping godoc
// @Summary Ping the server
// @Description Check server availability
// @Tags Health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Router /ping [get]
func Ping(c *gin.Context) {
	c.JSON(200, gin.H{"message": "pong"})
}

// @Summary Get user by ID
// @Description Get user details by user ID
// @Tags Users
// @Param	id path string  true "The Identification Numbers you want to get"
// @Success 200 {object} map[string]string
// @Router /users/:id [get]
func GetUser(c *gin.Context) {
	_, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	c.JSON(http.StatusOK, "ok")
}
