CREATE TABLE IF NOT EXISTS posts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL, 
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleteted_at TIMESTAMPTZ,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

-- ID        uint64         `json:"id" gorm:"primaryKey"`
-- 	UserID    uint64         `json:"user_id"`
-- 	Title     string         `json:"title"`
-- 	Body      string         `json:"body"`
-- 	CreatedAt time.Time      `json:"created_at"`
-- 	UpdatedAt time.Time      `json:"updated_at"`
-- 	DeletedAt gorm.DeletedAt `gorm:"index"`
-- 	User      *User          `json:"user" gorm:"foreignKey:UserID"`
-- 	Comments  []Comment       `json:"comments" gorm:"foreignKey:PostID"`