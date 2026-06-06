package store

import (
	"context"
	"gorm.io/gorm"
	"time"
)

// Post represents a blog post in the system.
type Post struct {
	ID        uint64         `json:"id" gorm:"primaryKey"`
	UserID    uint64         `json:"user_id"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	User      *User          `json:"user" gorm:"foreignKey:UserID"`
	Comments  []Comment       `json:"comments" gorm:"foreignKey:PostID"`
}

func (Post) TableName() string { return "posts" }

// PostStore represents a store for managing blog posts.
type PostStore struct {
	db *gorm.DB
}

// PostStore methods

func (s *PostStore) CreatePost(ctx context.Context, post *Post) error {
	return s.db.WithContext(ctx).Create(post).Error
}

func (s *PostStore) GetPostsByUserID(ctx context.Context, userID int64, page, pageSize int) ([]Post, error) {
	var posts []Post
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Offset((page - 1) * pageSize).Limit(pageSize).Find(&posts).Error
	if err != nil {
		return nil, err
	}
	return posts, nil
}

func (s *PostStore) GetPostByID(ctx context.Context, postID int64) (*Post, error) {
	var post Post
	err := s.db.WithContext(ctx).Preload("User").Preload("Comments").Where("id = ?", postID).First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (s *PostStore) DeletePost(ctx context.Context, postID uint64) error {
	return s.db.WithContext(ctx).Delete(&Post{}, postID).Error
}

func (s *PostStore) UpdatePost(ctx context.Context, post *Post) error {
	return s.db.WithContext(ctx).Save(post).Error
}