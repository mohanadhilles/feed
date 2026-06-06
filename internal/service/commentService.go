package service

import (
	"context"
	"feed/internal/store"
)


type CommentService interface {
	CreateComment(ctx context.Context, comment *store.Comment, userID uint64, postID uint64) error
	GetCommentsByPostID(ctx context.Context, postID uint64, page, pageSize int) ([]store.Comment, error)
	DeleteComment(ctx context.Context, commentID uint64) error
	UpdateComment(ctx context.Context, comment *store.Comment) error
}

type commentService struct{
	store store.Storage
}

func ExportCommentService(s store.Storage) CommentService {
	return &commentService{store: s}
}

func (s *commentService) CreateComment(ctx context.Context, comment *store.Comment, userID uint64, postID uint64) error {
	comment.UserID = userID
	comment.PostID = postID
	return s.store.Comment.CreateComment(ctx, comment)
}

func (s *commentService) GetCommentsByPostID(ctx context.Context, postID uint64, page, pageSize int) ([]store.Comment, error) {
	return s.store.Comment.GetCommentsByPostID(ctx, postID, page, pageSize)
}

func (s *commentService) DeleteComment(ctx context.Context, commentID uint64) error {
		comment, err := s.store.Comment.GetCommentByID(ctx, commentID)
		if err != nil {
			return err
		}

		// Check if the comment belongs to the user
		if !checkCommentOwnership(ctx, comment, comment.UserID) {
			return nil // or return an appropriate error indicating unauthorized access
		}
	return s.store.Comment.DeleteComment(ctx, commentID)
}

func (s *commentService) UpdateComment(ctx context.Context, comment *store.Comment) error {
		existingComment, err := s.store.Comment.GetCommentByID(ctx, comment.ID)
		if err != nil {
			return err
		}

		// Check if the comment belongs to the user
		if !checkCommentOwnership(ctx, existingComment, comment.UserID) {
			return nil // or return an appropriate error indicating unauthorized access
		}
		existingComment.Content = comment.Content
		existingComment.UpdatedAt = comment.UpdatedAt
		
	return s.store.Comment.UpdateComment(ctx, comment)
}

func checkCommentOwnership(ctx context.Context, comment *store.Comment, userID uint64) bool {
	return comment.UserID == userID
}