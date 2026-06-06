package service

import (
	"context"
	"feed/internal/store"
)

type userService struct {
	store store.Storage
}


type UserService interface {
	CreateUser(ctx context.Context, user *store.User) (store.User, error)
	GetUserByUsername(ctx context.Context, username string) (*store.User, error)
	Me(ctx context.Context, userID uint64) (*store.User, error)
}


func ExportUserService(s store.Storage) UserService {
	return &userService{store: s}
}

func (s *userService) Me(ctx context.Context, userID uint64) (*store.User, error) {
	return s.store.User.Me(ctx, userID)
}

func (s *userService) CreateUser(ctx context.Context, user *store.User) (store.User, error) {
	return s.store.User.CreateUser(ctx, user)
}

func (s *userService) GetUserByUsername(ctx context.Context, username string) (*store.User, error) {
	return s.store.User.GetUserByUsername(ctx, username)
}
