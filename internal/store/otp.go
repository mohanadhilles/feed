package store

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type OTP struct {
	ID        uint64         `json:"id" gorm:"primaryKey"`
	UserID    uint64         `json:"user_id" gorm:"index;nillable"`
	IsUsed    bool           `json:"is_used"`
	Username  string         `json:"username"`
	Code      string         `json:"code"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (OTP) TableName() string { return "otp_codes" }

type OTPStore struct {
	db *gorm.DB
}

func (s *OTPStore) CreateOTP(ctx context.Context, otp *OTP) error {
	return s.db.WithContext(ctx).Create(otp).Error
}

func (s *OTPStore) GetOTPByUsername(ctx context.Context, username string) (*OTP, error) {
	var otp OTP
	err := s.db.WithContext(ctx).Where("username = ?", username).First(&otp).Error
	if err != nil {
		return nil, err
	}
	return &otp, nil
}

func (s *OTPStore) VerifyOTP(ctx context.Context, username string, code string) (bool, error) {
	var otp OTP
	err := s.db.WithContext(ctx).Where("username = ? AND code = ?", username, code).First(&otp).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *OTPStore) UpdateOTP(ctx context.Context, otp *OTP) error {
	return s.db.WithContext(ctx).Save(otp).Error
}
