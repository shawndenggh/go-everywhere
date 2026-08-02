package user

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const testOrigin = "http://localhost:3000"

func TestRegisterProfileUpdateAndIndependentLogout(t *testing.T) {
	database := testDatabase(t)
	router := testRouter(database)

	register := performJSONRequest(t, router, http.MethodPost, "/users/register", map[string]string{
		"email":    "  Shawn@Example.com ",
		"password": "password123",
		"nickname": "  Shawn  ",
	}, nil, map[string]string{"Origin": testOrigin})
	if register.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d: %s", register.Code, http.StatusCreated, register.Body.String())
	}
	if got := register.Header().Get("Access-Control-Allow-Origin"); got != testOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, testOrigin)
	}
	if got := register.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want true", got)
	}

	var registered struct {
		User      UserResponse `json:"user"`
		CSRFToken string       `json:"csrf_token"`
	}
	decodeJSON(t, register, &registered)
	if registered.User.Email != "shawn@example.com" || registered.User.Nickname != "Shawn" {
		t.Errorf("registered user = %#v", registered.User)
	}
	if registered.CSRFToken == "" {
		t.Fatal("csrf_token is empty")
	}

	sessionCookie := responseCookie(t, register, sessionCookieName)
	csrfCookie := responseCookie(t, register, csrfCookieName)
	if !sessionCookie.HttpOnly || csrfCookie.HttpOnly {
		t.Errorf("cookie HttpOnly flags: session=%t csrf=%t", sessionCookie.HttpOnly, csrfCookie.HttpOnly)
	}
	if sessionCookie.Secure || csrfCookie.Secure {
		t.Error("local cookies must not be Secure")
	}
	if sessionCookie.SameSite != http.SameSiteLaxMode || csrfCookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("local SameSite flags: session=%v csrf=%v", sessionCookie.SameSite, csrfCookie.SameSite)
	}
	if csrfCookie.Value != registered.CSRFToken {
		t.Error("csrf response token and cookie differ")
	}

	var storedUser User
	if err := database.Where("email = ?", "shawn@example.com").First(&storedUser).Error; err != nil {
		t.Fatalf("find stored user: %v", err)
	}
	if storedUser.PasswordHash == "password123" {
		t.Fatal("plaintext password was stored")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(storedUser.PasswordHash), []byte("password123")); err != nil {
		t.Fatalf("stored password hash does not match: %v", err)
	}
	var storedSession Session
	if err := database.First(&storedSession, "token_hash = ?", hashSecret(sessionCookie.Value)).Error; err != nil {
		t.Fatalf("find stored session: %v", err)
	}
	if storedSession.TokenHash == sessionCookie.Value || storedSession.CSRFHash == csrfCookie.Value {
		t.Fatal("raw session secret was stored")
	}
	if remaining := time.Until(storedSession.ExpiresAt); remaining < 6*24*time.Hour || remaining > 7*24*time.Hour {
		t.Errorf("session lifetime = %v, want about 7 days", remaining)
	}

	cookies := []*http.Cookie{sessionCookie, csrfCookie}
	profile := performJSONRequest(t, router, http.MethodGet, "/users/me", nil, cookies, nil)
	if profile.Code != http.StatusOK {
		t.Fatalf("profile status = %d, want %d: %s", profile.Code, http.StatusOK, profile.Body.String())
	}

	csrf := performJSONRequest(t, router, http.MethodGet, "/users/csrf", nil, cookies, nil)
	if csrf.Code != http.StatusOK {
		t.Fatalf("csrf status = %d, want %d: %s", csrf.Code, http.StatusOK, csrf.Body.String())
	}
	var csrfBody map[string]string
	decodeJSON(t, csrf, &csrfBody)
	if csrfBody["csrf_token"] != csrfCookie.Value {
		t.Errorf("recovered csrf token = %q, want cookie value", csrfBody["csrf_token"])
	}

	missingCSRF := performJSONRequest(t, router, http.MethodPatch, "/users/me", map[string]string{
		"nickname": "New Name",
	}, cookies, nil)
	if missingCSRF.Code != http.StatusForbidden {
		t.Errorf("missing CSRF status = %d, want %d", missingCSRF.Code, http.StatusForbidden)
	}
	mismatchedCSRF := performJSONRequest(t, router, http.MethodPatch, "/users/me", map[string]string{
		"nickname": "New Name",
	}, cookies, map[string]string{"X-CSRF-Token": "wrong-token"})
	if mismatchedCSRF.Code != http.StatusForbidden {
		t.Errorf("mismatched CSRF status = %d, want %d", mismatchedCSRF.Code, http.StatusForbidden)
	}

	updated := performJSONRequest(t, router, http.MethodPatch, "/users/me", map[string]string{
		"nickname": "  New Name  ",
	}, cookies, map[string]string{"X-CSRF-Token": csrfCookie.Value})
	if updated.Code != http.StatusOK {
		t.Fatalf("update profile status = %d, want %d: %s", updated.Code, http.StatusOK, updated.Body.String())
	}
	var updatedBody struct {
		User UserResponse `json:"user"`
	}
	decodeJSON(t, updated, &updatedBody)
	if updatedBody.User.Nickname != "New Name" || updatedBody.User.Email != "shawn@example.com" {
		t.Errorf("updated user = %#v", updatedBody.User)
	}

	secondLogin := performJSONRequest(t, router, http.MethodPost, "/users/login", map[string]string{
		"email":    "shawn@example.com",
		"password": "password123",
	}, nil, nil)
	if secondLogin.Code != http.StatusOK {
		t.Fatalf("second login status = %d: %s", secondLogin.Code, secondLogin.Body.String())
	}
	secondCookies := []*http.Cookie{
		responseCookie(t, secondLogin, sessionCookieName),
		responseCookie(t, secondLogin, csrfCookieName),
	}

	logout := performJSONRequest(t, router, http.MethodPost, "/users/logout", nil, cookies, map[string]string{
		"X-CSRF-Token": csrfCookie.Value,
	})
	if logout.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d: %s", logout.Code, http.StatusNoContent, logout.Body.String())
	}
	if responseCookie(t, logout, sessionCookieName).MaxAge >= 0 || responseCookie(t, logout, csrfCookieName).MaxAge >= 0 {
		t.Error("logout did not expire both cookies")
	}

	oldSession := performJSONRequest(t, router, http.MethodGet, "/users/me", nil, cookies, nil)
	if oldSession.Code != http.StatusUnauthorized {
		t.Errorf("logged-out session status = %d, want %d", oldSession.Code, http.StatusUnauthorized)
	}
	secondSession := performJSONRequest(t, router, http.MethodGet, "/users/me", nil, secondCookies, nil)
	if secondSession.Code != http.StatusOK {
		t.Errorf("second device session status = %d, want %d", secondSession.Code, http.StatusOK)
	}
}

func TestRegistrationAndLoginValidation(t *testing.T) {
	database := testDatabase(t)
	router := testRouter(database)

	tests := []struct {
		name string
		body map[string]string
	}{
		{name: "invalid email", body: map[string]string{"email": "not-an-email", "password": "password123", "nickname": "Shawn"}},
		{name: "short password", body: map[string]string{"email": "shawn@example.com", "password": "short", "nickname": "Shawn"}},
		{name: "blank nickname", body: map[string]string{"email": "shawn@example.com", "password": "password123", "nickname": "   "}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := performJSONRequest(t, router, http.MethodPost, "/users/register", tt.body, nil, nil)
			if response.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
			}
		})
	}

	unknownField := performJSONRequest(t, router, http.MethodPost, "/users/register", map[string]string{
		"email": "shawn@example.com", "password": "password123", "nickname": "Shawn", "role": "admin",
	}, nil, nil)
	if unknownField.Code != http.StatusBadRequest {
		t.Errorf("unknown field status = %d, want %d", unknownField.Code, http.StatusBadRequest)
	}

	created := performJSONRequest(t, router, http.MethodPost, "/users/register", map[string]string{
		"email": "shawn@example.com", "password": "password123", "nickname": "Shawn",
	}, nil, nil)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", created.Code, created.Body.String())
	}
	duplicate := performJSONRequest(t, router, http.MethodPost, "/users/register", map[string]string{
		"email": " SHAWN@EXAMPLE.COM ", "password": "another-password", "nickname": "Other",
	}, nil, nil)
	if duplicate.Code != http.StatusConflict {
		t.Errorf("duplicate status = %d, want %d: %s", duplicate.Code, http.StatusConflict, duplicate.Body.String())
	}

	for _, credentials := range []map[string]string{
		{"email": "missing@example.com", "password": "password123"},
		{"email": "shawn@example.com", "password": "wrong-password"},
	} {
		response := performJSONRequest(t, router, http.MethodPost, "/users/login", credentials, nil, nil)
		if response.Code != http.StatusUnauthorized || response.Body.String() != "{\"error\":\"invalid email or password\"}" {
			t.Errorf("invalid login = %d %s", response.Code, response.Body.String())
		}
	}
}

func TestCORSAndExpiredSession(t *testing.T) {
	database := testDatabase(t)
	router := testRouter(database)

	preflight := performJSONRequest(t, router, http.MethodOptions, "/users/me", nil, nil, map[string]string{
		"Origin": testOrigin,
	})
	if preflight.Code != http.StatusNoContent {
		t.Errorf("preflight status = %d, want %d", preflight.Code, http.StatusNoContent)
	}

	denied := performJSONRequest(t, router, http.MethodPost, "/users/register", map[string]string{
		"email": "blocked@example.com", "password": "password123", "nickname": "Blocked",
	}, nil, map[string]string{"Origin": "https://evil.example"})
	if denied.Code != http.StatusForbidden {
		t.Errorf("denied origin status = %d, want %d", denied.Code, http.StatusForbidden)
	}

	register := performJSONRequest(t, router, http.MethodPost, "/users/register", map[string]string{
		"email": "expires@example.com", "password": "password123", "nickname": "Expires",
	}, nil, nil)
	if register.Code != http.StatusCreated {
		t.Fatalf("register status = %d: %s", register.Code, register.Body.String())
	}
	sessionCookie := responseCookie(t, register, sessionCookieName)
	if err := database.Model(&Session{}).
		Where("token_hash = ?", hashSecret(sessionCookie.Value)).
		Update("expires_at", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatalf("expire session: %v", err)
	}

	expired := performJSONRequest(t, router, http.MethodGet, "/users/me", nil, []*http.Cookie{sessionCookie}, nil)
	if expired.Code != http.StatusUnauthorized {
		t.Errorf("expired session status = %d, want %d", expired.Code, http.StatusUnauthorized)
	}
	var count int64
	if err := database.Model(&Session{}).Where("token_hash = ?", hashSecret(sessionCookie.Value)).Count(&count).Error; err != nil {
		t.Fatalf("count expired session: %v", err)
	}
	if count != 0 {
		t.Errorf("expired session count = %d, want 0", count)
	}
}

func TestSecureCookiesUseSameSiteNone(t *testing.T) {
	database := testDatabase(t)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(NewService(NewStore(database)), HTTPConfig{
		AllowedOrigins: []string{"https://app.example.com"},
		CookieSecure:   true,
	})
	handler.RegisterRoutes(router)

	register := performJSONRequest(t, router, http.MethodPost, "/users/register", map[string]string{
		"email": "secure@example.com", "password": "password123", "nickname": "Secure",
	}, nil, map[string]string{"Origin": "https://app.example.com"})
	if register.Code != http.StatusCreated {
		t.Fatalf("register status = %d: %s", register.Code, register.Body.String())
	}
	for _, name := range []string{sessionCookieName, csrfCookieName} {
		cookie := responseCookie(t, register, name)
		if !cookie.Secure || cookie.SameSite != http.SameSiteNoneMode {
			t.Errorf("cookie %s: Secure=%t SameSite=%v", name, cookie.Secure, cookie.SameSite)
		}
	}
}

func TestConcurrentRegistrationKeepsEmailUnique(t *testing.T) {
	database := testDatabase(t)
	service := NewService(NewStore(database))

	const attempts = 2
	errorsChannel := make(chan error, attempts)
	var waitGroup sync.WaitGroup
	for index := 0; index < attempts; index++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			_, err := service.Register(t.Context(), "same@example.com", "password123", "Same")
			errorsChannel <- err
		}()
	}
	waitGroup.Wait()
	close(errorsChannel)

	var successes, conflicts int
	for err := range errorsChannel {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrEmailExists):
			conflicts++
		default:
			t.Fatalf("unexpected registration error: %v", err)
		}
	}
	if successes != 1 || conflicts != attempts-1 {
		t.Errorf("successes=%d conflicts=%d", successes, conflicts)
	}
}

func testDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		TranslateError: true,
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := database.Exec("TRUNCATE TABLE sessions, users RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatalf("reset test database: %v", err)
	}
	t.Cleanup(func() {
		if err := database.Exec("TRUNCATE TABLE sessions, users RESTART IDENTITY CASCADE").Error; err != nil {
			t.Errorf("clean test database: %v", err)
		}
	})
	return database
}

func testRouter(database *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	gin.EnableJsonDecoderDisallowUnknownFields()
	router := gin.New()
	handler := NewHandler(NewService(NewStore(database)), HTTPConfig{AllowedOrigins: []string{testOrigin}})
	handler.RegisterRoutes(router)
	return router
}

func performJSONRequest(
	t *testing.T,
	router http.Handler,
	method string,
	target string,
	body any,
	cookies []*http.Cookie,
	headers map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()

	var requestBody bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&requestBody).Encode(body); err != nil {
			t.Fatalf("encode request: %v", err)
		}
	}
	request := httptest.NewRequest(method, target, &requestBody)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func responseCookie(t *testing.T, recorder *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("response cookie %q not found", name)
	return nil
}

func decodeJSON(t *testing.T, recorder *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.NewDecoder(recorder.Body).Decode(target); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}
