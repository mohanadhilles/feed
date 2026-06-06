package handler

import (
	"feed/internal/service"
	"feed/internal/service/auth"
	"feed/internal/store"
	"github.com/gin-gonic/gin"
	"strconv"
)

type postHandler struct {
	service service.PostService
}

type postRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func PostHandler(s service.PostService) *postHandler {
	return &postHandler{service: s}
}

func (h *postHandler) RegisterRoutes(rg *gin.RouterGroup) {
	postGroup := rg.Group("/").Use(auth.AuthMiddleware())
	{
		postGroup.POST("/", h.CreatePost)
		postGroup.GET("/user/:user_id", h.GetPostsByUserID)
		postGroup.GET("/:post_id", h.GetPostByID)
		postGroup.DELETE("/:post_id", h.DeletePost)
		postGroup.PUT("/:post_id", h.UpdatePost)
	}
}

func (h *postHandler) CreatePost(ctx *gin.Context) {
	var req postRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	userID := ctx.GetUint64("user_id") // Replace with actual user ID from authentication context
	post := &store.Post{
		Title: req.Title,
		Body:  req.Content,
	}
	err := h.service.CreatePost(ctx, post, userID)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to create post"})
		return
	}
	ctx.JSON(200, gin.H{"message": "Post created successfully", "post": post})
}

func (h *postHandler) GetPostsByUserID(ctx *gin.Context) {
	userID, err := strconv.ParseInt(ctx.Param("user_id"), 10, 64)
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	if err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}
	posts, err := h.service.GetPostsByUserID(ctx, userID, page, pageSize)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to retrieve posts"})
		return
	}
	ctx.JSON(200, gin.H{"posts": posts, "page": page, "page_size": pageSize})
}

func (h *postHandler) GetPostByID(ctx *gin.Context) {
	postID, err := strconv.ParseInt(ctx.Param("post_id"), 10, 64)
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))

	if err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid post ID"})
		return
	}
	post, err := h.service.GetPostByID(ctx, postID, page, pageSize)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to retrieve post"})
		return
	}
	ctx.JSON(200, gin.H{"post": post, "page": page, "page_size": pageSize})
}

func (h *postHandler) DeletePost(ctx *gin.Context) {
	postID, err := strconv.ParseUint(ctx.Param("post_id"), 10, 64)
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid post ID"})
		return
	}

	checkPostOwnership, err := h.service.GetPostByID(ctx, int64(postID), page, pageSize)

	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to retrieve post"})
		return
	}
	if checkPostOwnership == nil {
		ctx.JSON(404, gin.H{"error": "Post not found"})
		return
	}
	userID := ctx.GetUint64("user_id") // Replace with actual user ID from authentication context
	if checkPostOwnership.UserID != userID {
		ctx.JSON(403, gin.H{"error": "Unauthorized to delete this post"})
		return
	}

	err = h.service.DeletePost(ctx, postID, page, pageSize)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to delete post"})
		return
	}
	ctx.JSON(200, gin.H{"message": "Post deleted successfully"})
}

func (h *postHandler) UpdatePost(ctx *gin.Context) {
	postID, err := strconv.ParseUint(ctx.Param("post_id"), 10, 64)
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid post ID"})
		return
	}
	var req postRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	userID := ctx.GetUint64("user_id") // Replace with actual user ID from authentication context
	checkPostOwnership, err := h.service.GetPostByID(ctx, int64(postID), page, pageSize)

	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to retrieve post"})
		return
	}
	if checkPostOwnership == nil {
		ctx.JSON(404, gin.H{"error": "Post not found"})
		return
	}

	if checkPostOwnership.UserID != userID {
		ctx.JSON(403, gin.H{"error": "Unauthorized to update this post"})
		return
	}
	post := &store.Post{
		ID:    postID,
		Title: req.Title,
		Body:  req.Content,
	}
	err = h.service.UpdatePost(ctx, post)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to update post"})
		return
	}
	ctx.JSON(200, gin.H{"message": "Post updated successfully", "post": post, "page": page, "page_size": pageSize})
}
