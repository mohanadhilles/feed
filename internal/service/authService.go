package service

import (
	"context"
	"feed/internal/store"
	"fmt"
	"log"
	"math/rand"
	"time"
	"feed/internal/mailer"
)

type AuthService interface {
	CreateOTP(ctx context.Context, otp *store.OTP, user store.User) error
	VerifyOTP(ctx context.Context, username string, code string) (bool, error)
	GetOTPByUsername(ctx context.Context, username string) (*store.OTP, error)
	GetUserByUsername(ctx context.Context, username string) (*store.User, error)
}

type authService struct {
	store store.Storage
}

func ExportAuthService(s store.Storage) AuthService {
	return &authService{store: s}
}

func (s *authService) CreateOTP(ctx context.Context, otp *store.OTP, user store.User) error {
	createdUser, er := s.store.User.CreateUser(ctx, &store.User{Username: user.Username})
	if er != nil {
		return er
	}
	otp.UserID = createdUser.ID
	otp.Code = generateOTP()
	go func() {
		if err := mailer.Send(createdUser.Username, "Your OTP Code", fmt.Sprintf("Your OTP code is: %s", otp.Code)); err != nil {
		}
	}()
	return s.store.OTP.CreateOTP(ctx, otp)
}

func (s *authService) VerifyOTP(ctx context.Context, username string, code string) (bool, error) {
	otp, err := s.store.OTP.GetOTPByUsername(ctx, username)
	if err != nil {
		return false, err
	}
	if otp.IsUsed {
		log.Printf("OTP code for user %s has already been used", username)
		return false, fmt.Errorf("OTP code has already been used")
	}
	if otp.Code != code {
		return false, nil
	}
	otp.IsUsed = true
	err = s.store.OTP.UpdateOTP(ctx, otp)
	if err != nil {
		return false, err
	}

	return s.store.OTP.VerifyOTP(ctx, username, code)
}

func (s *authService) GetOTPByUsername(ctx context.Context, username string) (*store.OTP, error) {
	return s.store.OTP.GetOTPByUsername(ctx, username)
}

func (s *authService) GetUserByUsername(ctx context.Context, username string) (*store.User, error) {
	return s.store.User.GetUserByUsername(ctx, username)
}

// generate OTP random 6 digit code
func generateOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(900000)+100000)
}
