package service

import (
	"context"
	"feed/internal/store"
)

type postService struct {
	store store.Storage
}

type PostService interface {
	CreatePost(ctx context.Context, post *store.Post, userID uint64) error
	GetPostsByUserID(ctx context.Context, userID int64, page, pageSize int) ([]store.Post, error)
	GetPostByID(ctx context.Context, postID int64, page, pageSize int) (*store.Post, error)
	DeletePost(ctx context.Context, postID uint64, page, pageSize int) error
	UpdatePost(ctx context.Context, post *store.Post) error
}


func ExportPostService(s store.Storage) PostService {
	return &postService{store: s}
}

func (s *postService) CreatePost(ctx context.Context, post *store.Post, userID uint64) error {
	post.UserID = userID
	return s.store.Post.CreatePost(ctx, post)
}

func (s *postService) GetPostsByUserID(ctx context.Context, userID int64, page, pageSize int) ([]store.Post, error) {

	return s.store.Post.GetPostsByUserID(ctx, userID, page, pageSize)
}

func (s *postService) GetPostByID(ctx context.Context, postID int64, page, pageSize int) (*store.Post, error) {
	post, err := s.store.Post.GetPostByID(ctx, postID)
	if err != nil {
		return nil, err
	}
	start := (page - 1) * pageSize
	if start >= len(post.Comments) {
		post.Comments = nil
		return post, nil
	}
	end := start + pageSize
	if end > len(post.Comments) {
		end = len(post.Comments)
	}
	post.Comments = post.Comments[start:end]
	return post, nil
}


func (s *postService) DeletePost(ctx context.Context, postID uint64, page, pageSize int) error {
	post, err := s.store.Post.GetPostByID(ctx, int64(postID))
	if err != nil {
		return err
	}

	// Check if the post belongs to the user
	if !checkPostOwnership(post, post.UserID) {
		return nil // or return an appropriate error indicating unauthorized access
	}
	return s.store.Post.DeletePost(ctx, postID)
}

func (s *postService) UpdatePost(ctx context.Context, post *store.Post) error {
	existingPost, err := s.store.Post.GetPostByID(ctx, int64(post.ID))
	if err != nil {
		return err
	}

	// Check if the post belongs to the user
	if !checkPostOwnership(existingPost, post.UserID) {
		return nil // or return an appropriate error indicating unauthorized access
	}
	existingPost.Title = post.Title
	existingPost.Body = post.Body
	existingPost.UpdatedAt = post.UpdatedAt

	return s.store.Post.UpdatePost(ctx, existingPost)
}

func checkPostOwnership(post *store.Post, userID uint64) bool {
	return post.UserID == userID
}