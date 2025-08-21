package controller

import (
	"gin-root/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MembershipController struct {
	service service.MembershipService
}

func NewMembershipController(s service.MembershipService) *MembershipController {
	return &MembershipController{service: s}
}

// CreateMembership godoc
// @Summary Create membership card for a user
// @Tags Memberships
// @Accept json
// @Produce json
// @Param body body model.MembershipRequest true "Membership request"
// @Success 201 {object} map[string]interface{} "Membership created"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /memberships [post]
func (c *MembershipController) CreateMembership(ctx *gin.Context) {
	var req struct {
		UserID string `json:"user_id" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	m, err := c.service.CreateMembership(ctx, req.UserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, m)
}
