package user

import "time"

// User is the persisted account model. PasswordHash is never exposed through
// the HTTP response type below.
type User struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement"`
	Email        string    `gorm:"type:varchar(254);not null;uniqueIndex:idx_users_email"`
	PasswordHash string    `gorm:"type:varchar(60);not null"`
	Nickname     string    `gorm:"type:varchar(50);not null"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}

// Session stores only hashes of the secrets sent to the browser.
type Session struct {
	TokenHash string    `gorm:"type:char(64);primaryKey"`
	UserID    uint64    `gorm:"not null;index:idx_sessions_user_id"`
	User      User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	CSRFHash  string    `gorm:"type:char(64);not null"`
	CreatedAt time.Time `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null;index:idx_sessions_expires_at"`
}

// UserResponse contains the public account fields returned by the API.
type UserResponse struct {
	ID        uint64    `json:"id"`
	Email     string    `json:"email"`
	Nickname  string    `json:"nickname"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newUserResponse(account User) UserResponse {
	return UserResponse{
		ID:        account.ID,
		Email:     account.Email,
		Nickname:  account.Nickname,
		CreatedAt: account.CreatedAt,
		UpdatedAt: account.UpdatedAt,
	}
}
