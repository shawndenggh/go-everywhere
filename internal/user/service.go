package user

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	defaultSessionTTL = 7 * 24 * time.Hour
	secretBytes       = 32
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthenticated    = errors.New("authentication required")
	ErrInvalidCSRF        = errors.New("invalid csrf token")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type AuthResult struct {
	User         UserResponse
	SessionToken string
	CSRFToken    string
	ExpiresAt    time.Time
}

type AuthenticatedSession struct {
	User      UserResponse
	TokenHash string
	CSRFHash  string
	ExpiresAt time.Time
}

type Service struct {
	store         *Store
	now           func() time.Time
	random        io.Reader
	sessionTTL    time.Duration
	dummyPassword []byte
}

func NewService(store *Store) *Service {
	dummyPassword, err := bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)
	if err != nil {
		panic(fmt.Sprintf("create dummy password hash: %v", err))
	}

	return &Service{
		store:         store,
		now:           time.Now,
		random:        rand.Reader,
		sessionTTL:    defaultSessionTTL,
		dummyPassword: dummyPassword,
	}
}

func (s *Service) Register(ctx context.Context, email, password, nickname string) (AuthResult, error) {
	normalizedEmail, err := validateEmail(email)
	if err != nil {
		return AuthResult{}, err
	}
	if err := validatePassword(password); err != nil {
		return AuthResult{}, err
	}
	normalizedNickname, err := validateNickname(nickname)
	if err != nil {
		return AuthResult{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}

	session, sessionToken, csrfToken, err := s.newSession()
	if err != nil {
		return AuthResult{}, err
	}
	account := User{
		Email:        normalizedEmail,
		PasswordHash: string(passwordHash),
		Nickname:     normalizedNickname,
	}
	if err := s.store.CreateUserWithSession(ctx, &account, &session); err != nil {
		return AuthResult{}, err
	}

	return newAuthResult(account, session, sessionToken, csrfToken), nil
}

func (s *Service) Login(ctx context.Context, email, password string) (AuthResult, error) {
	normalizedEmail, err := validateEmail(email)
	if err != nil || len(password) == 0 || len(password) > 72 {
		_ = bcrypt.CompareHashAndPassword(s.dummyPassword, []byte(password))
		return AuthResult{}, ErrInvalidCredentials
	}

	account, err := s.store.FindUserByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(s.dummyPassword, []byte(password))
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(password)); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	now := s.now().UTC()
	if err := s.store.DeleteExpiredSessions(ctx, now); err != nil {
		return AuthResult{}, err
	}
	session, sessionToken, csrfToken, err := s.newSession()
	if err != nil {
		return AuthResult{}, err
	}
	session.UserID = account.ID
	if err := s.store.CreateSession(ctx, &session); err != nil {
		return AuthResult{}, err
	}

	return newAuthResult(account, session, sessionToken, csrfToken), nil
}

func (s *Service) Authenticate(ctx context.Context, sessionToken string) (AuthenticatedSession, error) {
	if sessionToken == "" {
		return AuthenticatedSession{}, ErrUnauthenticated
	}

	tokenHash := hashSecret(sessionToken)
	session, err := s.store.FindSession(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, ErrSessionMissing) {
			return AuthenticatedSession{}, ErrUnauthenticated
		}
		return AuthenticatedSession{}, err
	}
	if !session.ExpiresAt.After(s.now().UTC()) {
		if err := s.store.DeleteSession(ctx, tokenHash); err != nil {
			return AuthenticatedSession{}, err
		}
		return AuthenticatedSession{}, ErrUnauthenticated
	}

	return AuthenticatedSession{
		User:      newUserResponse(session.User),
		TokenHash: session.TokenHash,
		CSRFHash:  session.CSRFHash,
		ExpiresAt: session.ExpiresAt,
	}, nil
}

func (s *Service) ValidateCSRF(session AuthenticatedSession, cookieToken, headerToken string) error {
	if cookieToken == "" || headerToken == "" {
		return ErrInvalidCSRF
	}
	if subtle.ConstantTimeCompare([]byte(cookieToken), []byte(headerToken)) != 1 {
		return ErrInvalidCSRF
	}
	if subtle.ConstantTimeCompare([]byte(hashSecret(headerToken)), []byte(session.CSRFHash)) != 1 {
		return ErrInvalidCSRF
	}
	return nil
}

func (s *Service) RecoverCSRF(session AuthenticatedSession, cookieToken string) (string, error) {
	if cookieToken == "" {
		return "", ErrInvalidCSRF
	}
	if subtle.ConstantTimeCompare([]byte(hashSecret(cookieToken)), []byte(session.CSRFHash)) != 1 {
		return "", ErrInvalidCSRF
	}
	return cookieToken, nil
}

func (s *Service) UpdateNickname(ctx context.Context, userID uint64, nickname string) (UserResponse, error) {
	normalizedNickname, err := validateNickname(nickname)
	if err != nil {
		return UserResponse{}, err
	}
	account, err := s.store.UpdateNickname(ctx, userID, normalizedNickname)
	if err != nil {
		return UserResponse{}, err
	}
	return newUserResponse(account), nil
}

func (s *Service) Logout(ctx context.Context, tokenHash string) error {
	return s.store.DeleteSession(ctx, tokenHash)
}

func (s *Service) newSession() (Session, string, string, error) {
	sessionToken, err := randomSecret(s.random)
	if err != nil {
		return Session{}, "", "", fmt.Errorf("generate session token: %w", err)
	}
	csrfToken, err := randomSecret(s.random)
	if err != nil {
		return Session{}, "", "", fmt.Errorf("generate csrf token: %w", err)
	}

	now := s.now().UTC()
	session := Session{
		TokenHash: hashSecret(sessionToken),
		CSRFHash:  hashSecret(csrfToken),
		CreatedAt: now,
		ExpiresAt: now.Add(s.sessionTTL),
	}
	return session, sessionToken, csrfToken, nil
}

func newAuthResult(account User, session Session, sessionToken, csrfToken string) AuthResult {
	return AuthResult{
		User:         newUserResponse(account),
		SessionToken: sessionToken,
		CSRFToken:    csrfToken,
		ExpiresAt:    session.ExpiresAt,
	}
}

func validateEmail(value string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(value))
	if email == "" || len(email) > 254 {
		return "", &ValidationError{Message: "email is invalid"}
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", &ValidationError{Message: "email is invalid"}
	}
	return email, nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > 72 {
		return &ValidationError{Message: "password must be 8 to 72 bytes"}
	}
	return nil
}

func validateNickname(value string) (string, error) {
	nickname := strings.TrimSpace(value)
	length := utf8.RuneCountInString(nickname)
	if length < 1 || length > 50 {
		return "", &ValidationError{Message: "nickname must be 1 to 50 characters"}
	}
	return nickname, nil
}

func randomSecret(reader io.Reader) (string, error) {
	buffer := make([]byte, secretBytes)
	if _, err := io.ReadFull(reader, buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}
