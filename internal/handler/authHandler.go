package handler

import (
	"context"
	"feed/internal/service"
	"feed/internal/store"
	"github.com/gin-gonic/gin"
	"feed/internal/service/auth"
)

type authHandler struct {
	service service.AuthService
}

type otpRequest struct {
		Username string `json:"username" binding:"required,email"`
}

type otpVerifyRequest struct {
	Username string `json:"username" binding:"required,email"`
	Code     string `json:"code" binding:"required"`
}


func AuthHandler(s service.AuthService) *authHandler {
	return &authHandler{service: s}
}

func (h *authHandler) RequestOTP(ctx *gin.Context) {
	var req otpRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	err := h.service.CreateOTP(context.Background(), &store.OTP{Username: req.Username}, store.User{Username: req.Username})
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to create OTP"})
		return
	}

	ctx.JSON(200, gin.H{"message": "OTP created successfully"})
}

func (h *authHandler) VerifyOTP(ctx *gin.Context) {
	var req otpVerifyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	valid, err := h.service.VerifyOTP(context.Background(), req.Username, req.Code)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to verify OTP"})
		return
	}
	if !valid {
		ctx.JSON(401, gin.H{"error": "Invalid OTP"})
		return
	}

	user, err :=h.service.GetUserByUsername(context.Background(), req.Username)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to retrieve user"})
		return
	}
	if user == nil {
		ctx.JSON(404, gin.H{"error": "User not found"})
		return
	}	
	token := auth.GenerateToken(user.ID)

	ctx.JSON(200, gin.H{"token": token})


	ctx.JSON(200, gin.H{"message": "OTP verified successfully"})
}

func (h *authHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/request-otp", h.RequestOTP)
	rg.POST("/verify-otp", h.VerifyOTP)
}

