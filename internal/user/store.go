package user

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrEmailExists    = errors.New("email already registered")
	ErrUserNotFound   = errors.New("user not found")
	ErrSessionMissing = errors.New("session not found")
)

// Store keeps all PostgreSQL access in one place so HTTP and security logic do
// not depend on GORM query details.
type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateUserWithSession(ctx context.Context, account *User, session *Session) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(account).Error; err != nil {
			return err
		}

		session.UserID = account.ID
		return tx.Create(session).Error
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrEmailExists
	}

	return err
}

func (s *Store) FindUserByEmail(ctx context.Context, email string) (User, error) {
	var account User
	if err := s.db.WithContext(ctx).Where("email = ?", email).First(&account).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}

	return account, nil
}

func (s *Store) CreateSession(ctx context.Context, session *Session) error {
	return s.db.WithContext(ctx).Create(session).Error
}

func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	return s.db.WithContext(ctx).Where("expires_at <= ?", now).Delete(&Session{}).Error
}

func (s *Store) FindSession(ctx context.Context, tokenHash string) (Session, error) {
	var session Session
	err := s.db.WithContext(ctx).
		Preload("User").
		Where("token_hash = ?", tokenHash).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Session{}, ErrSessionMissing
		}
		return Session{}, err
	}

	return session, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	return s.db.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&Session{}).Error
}

func (s *Store) UpdateNickname(ctx context.Context, userID uint64, nickname string) (User, error) {
	result := s.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("nickname", nickname)
	if result.Error != nil {
		return User{}, result.Error
	}
	if result.RowsAffected == 0 {
		return User{}, ErrUserNotFound
	}

	var account User
	if err := s.db.WithContext(ctx).First(&account, userID).Error; err != nil {
		return User{}, err
	}
	return account, nil
}
