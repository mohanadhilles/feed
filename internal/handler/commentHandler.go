package handler

import (
	"feed/internal/service"
	"feed/internal/service/auth"
	"feed/internal/store"
	"strconv"

	"github.com/gin-gonic/gin"
)

type commentHandler struct {
	service service.CommentService
}

type commentRequest struct {
	Content string `json:"content" binding:"required"`
}

func CommentHandler(service service.CommentService) *commentHandler {
	return &commentHandler{service: service}
}

func (h *commentHandler) RegisterRoutes(rg *gin.RouterGroup) {
	commentGroup := rg.Group("/posts/:post_id/comments").Use(auth.AuthMiddleware())
	{
		commentGroup.POST("/", h.CreateComment)
		commentGroup.GET("/", h.GetCommentByPostID)
	}
}

func (h *commentHandler) CreateComment(ctx *gin.Context) {
	var req commentRequest
	postId, err := strconv.ParseInt(ctx.Param("post_id"), 10, 64)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid post ID"})
		return
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid request"})
		return
	}
	userID := ctx.GetUint64("user_id") // Replace with actual user ID from authentication context
	postID := uint64(postId)
	comment := &store.Comment{
		Content: req.Content,
	}
	err = h.service.CreateComment(ctx, comment, userID, postID)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to create comment"})
		return
	}
	ctx.JSON(200, gin.H{"message": "Comment created successfully", "comment": comment})
}

func (h *commentHandler) GetCommentByPostID(ctx *gin.Context) {
	postId, err := strconv.ParseInt(ctx.Param("post_id"), 10, 64)
		page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))

	if err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid post ID"})
		return
	}

	postID := uint64(postId)
	comments, err := h.service.GetCommentsByPostID(ctx, postID, page, pageSize)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to retrieve comments"})
		return
	}
	ctx.JSON(200, gin.H{"comments": comments, "page": page, "page_size": pageSize})
}
