package handler

import (
	"feed/internal/service"
	"feed/internal/service/auth"

	"github.com/gin-gonic/gin"

)

type userHandler struct {
	service service.UserService
}

func UserHandler(s service.UserService) *userHandler {
	return &userHandler{service: s}
}

func (h *userHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/me", auth.AuthMiddleware(), h.Me)
	rg.GET("/:username", h.GetUserByUsername)
}

func (h *userHandler) Me(ctx *gin.Context) {
	userID := ctx.GetUint64("user_id") // Replace with actual user ID from authentication context
	user, err := h.service.Me(ctx, userID)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to retrieve user"})
		return
	}
	if user == nil {
		ctx.JSON(404, gin.H{"error": "User not found"})
		return
	}
	ctx.JSON(200, gin.H{"user": user})
}


func (h *userHandler) GetUserByUsername(ctx *gin.Context) {
	username := ctx.Param("username")
	user, err := h.service.GetUserByUsername(ctx, username)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to retrieve user"})
		return
	}
	if user == nil {
		ctx.JSON(404, gin.H{"error": "User not found"})
		return
	}
	ctx.JSON(200, gin.H{"user": user})
}
