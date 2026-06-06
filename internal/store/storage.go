package store

import (
	"context"
	"gorm.io/gorm"
)

type Storage struct {
	User interface {
		CreateUser(context.Context, *User) (User, error)
		GetUserByUsername(context.Context, string) (*User, error)
		Me(context.Context, uint64) (*User, error)
	}

	Post interface {
		CreatePost(context.Context, *Post) error
		GetPostsByUserID(context.Context, int64, int, int) ([]Post, error)
		GetPostByID(context.Context, int64) (*Post, error)
		DeletePost(context.Context, uint64) error
		UpdatePost(context.Context, *Post) error
	}
	OTP interface {
		CreateOTP(context.Context, *OTP) error
		VerifyOTP(context.Context, string, string) (bool, error)
		GetOTPByUsername(context.Context, string) (*OTP, error)
		UpdateOTP(context.Context, *OTP) error
	}

	Comment interface {
		CreateComment(context.Context, *Comment) error
		GetCommentsByPostID(context.Context, uint64, int, int) ([]Comment, error)
		DeleteComment(context.Context, uint64) error
		UpdateComment(context.Context, *Comment) error
		GetCommentByID(context.Context, uint64) (*Comment, error)
	}
}

func ExportStorage(db *gorm.DB) Storage {
	return Storage{
		User: &UserStore{db: db},
		Post: &PostStore{db: db},
		OTP:  &OTPStore{db: db},
		Comment: &CommentStore{db: db},
	}
}
