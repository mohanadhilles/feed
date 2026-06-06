package store

import (
	"context"
	"gorm.io/gorm"
	"time"
)

type Comment struct {
	ID        uint64         `json:"id" gorm:"primaryKey"`
	PostID    uint64         `json:"post_id"`
	UserID    uint64         `json:"user_id"`
	Content   string         `json:"content"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Post      *Post          `gorm:"foreignKey:PostID"`
	User      *User          `gorm:"foreignKey:UserID"`
}

func (Comment) TableName() string { return "comments" }

type CommentStore struct {
	db *gorm.DB
}

func (s *CommentStore) CreateComment(ctx context.Context, comment *Comment) error {
	return s.db.WithContext(ctx).Create(comment).Error
}

func (s *CommentStore) GetCommentByID(ctx context.Context, commentID uint64) (*Comment, error) {
	var comment Comment
	err := s.db.WithContext(ctx).Preload("User").Preload("Post").Where("id = ?", commentID).First(&comment).Error
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (s *CommentStore) GetCommentsByPostID(ctx context.Context, postID uint64, page, pageSize int) ([]Comment, error) {
	var comments []Comment
	offset := (page - 1) * pageSize
	err := s.db.WithContext(ctx).Preload("User").Preload("Post").Where("post_id = ?", postID).Offset(offset).Limit(pageSize).Find(&comments).Error
	if err != nil {
		return nil, err
	}
	return comments, nil
}

func (s *CommentStore) DeleteComment(ctx context.Context, commentID uint64) error {
	return s.db.WithContext(ctx).Delete(&Comment{}, commentID).Error
}

func (s *CommentStore) UpdateComment(ctx context.Context, comment *Comment) error {
	return s.db.WithContext(ctx).Save(comment).Error
}
