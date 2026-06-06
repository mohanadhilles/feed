package store

import (
	"context"
	"gorm.io/gorm"
	"time"
)

type User struct {
	ID        uint64         `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Posts     []Post         `json:"posts" gorm:"foreignKey:UserID"`
}

func (User) TableName() string { return "users" }

type UserStore struct {
	db *gorm.DB
}


func (s *UserStore) Me(ctx context.Context, userID uint64) (*User, error) {
	var user User
	err := s.db.WithContext(ctx).Preload("Posts").Where("id = ?", userID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}


func (s *UserStore) CreateUser(ctx context.Context, user *User) (User, error) {
	err := s.db.WithContext(ctx).FirstOrCreate(user, User{Username: user.Username}).Error
	return *user, err
}

func (s *UserStore) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var user User
	err := s.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
