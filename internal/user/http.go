package user

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	sessionCookieName = "go_everywhere_session"
	csrfCookieName    = "go_everywhere_csrf"
	sessionContextKey = "authenticated_session"
)

type HTTPConfig struct {
	AllowedOrigins []string
	CookieSecure   bool
}

type Handler struct {
	service        *Service
	allowedOrigins map[string]struct{}
	cookieSecure   bool
}

func NewHandler(service *Service, config HTTPConfig) *Handler {
	origins := make(map[string]struct{}, len(config.AllowedOrigins))
	for _, origin := range config.AllowedOrigins {
		origins[origin] = struct{}{}
	}
	return &Handler{
		service:        service,
		allowedOrigins: origins,
		cookieSecure:   config.CookieSecure,
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	users := router.Group("/users")
	users.Use(h.cors())
	users.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	users.POST("/register", h.register)
	users.POST("/login", h.login)

	authenticated := users.Group("")
	authenticated.Use(h.requireAuthentication())
	authenticated.GET("/csrf", h.csrf)
	authenticated.GET("/me", h.profile)
	authenticated.PATCH("/me", h.requireCSRF(), h.updateProfile)
	authenticated.POST("/logout", h.requireCSRF(), h.logout)
}

type registerRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type updateProfileRequest struct {
	Nickname string `json:"nickname" binding:"required"`
}

func (h *Handler) register(c *gin.Context) {
	var request registerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	result, err := h.service.Register(c.Request.Context(), request.Email, request.Password, request.Nickname)
	if err != nil {
		h.writeServiceError(c, err)
		return
	}
	h.setAuthenticationCookies(c, result)
	c.JSON(http.StatusCreated, gin.H{"user": result.User, "csrf_token": result.CSRFToken})
}

func (h *Handler) login(c *gin.Context) {
	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	result, err := h.service.Login(c.Request.Context(), request.Email, request.Password)
	if err != nil {
		h.writeServiceError(c, err)
		return
	}
	h.setAuthenticationCookies(c, result)
	c.JSON(http.StatusOK, gin.H{"user": result.User, "csrf_token": result.CSRFToken})
}

func (h *Handler) csrf(c *gin.Context) {
	session := authenticatedSession(c)
	cookieToken, err := c.Cookie(csrfCookieName)
	if err != nil {
		writeError(c, http.StatusForbidden, ErrInvalidCSRF.Error())
		return
	}
	token, err := h.service.RecoverCSRF(session, cookieToken)
	if err != nil {
		writeError(c, http.StatusForbidden, ErrInvalidCSRF.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"csrf_token": token})
}

func (h *Handler) profile(c *gin.Context) {
	session := authenticatedSession(c)
	c.JSON(http.StatusOK, gin.H{"user": session.User})
}

func (h *Handler) updateProfile(c *gin.Context) {
	var request updateProfileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	session := authenticatedSession(c)
	account, err := h.service.UpdateNickname(c.Request.Context(), session.User.ID, request.Nickname)
	if err != nil {
		h.writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": account})
}

func (h *Handler) logout(c *gin.Context) {
	session := authenticatedSession(c)
	if err := h.service.Logout(c.Request.Context(), session.TokenHash); err != nil {
		writeError(c, http.StatusInternalServerError, "internal server error")
		return
	}
	h.clearAuthenticationCookies(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) requireAuthentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionToken, err := c.Cookie(sessionCookieName)
		if err != nil {
			writeError(c, http.StatusUnauthorized, ErrUnauthenticated.Error())
			c.Abort()
			return
		}

		session, err := h.service.Authenticate(c.Request.Context(), sessionToken)
		if err != nil {
			if errors.Is(err, ErrUnauthenticated) {
				h.clearAuthenticationCookies(c)
				writeError(c, http.StatusUnauthorized, ErrUnauthenticated.Error())
			} else {
				writeError(c, http.StatusInternalServerError, "internal server error")
			}
			c.Abort()
			return
		}

		c.Set(sessionContextKey, session)
		c.Next()
	}
}

func (h *Handler) requireCSRF() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := authenticatedSession(c)
		cookieToken, err := c.Cookie(csrfCookieName)
		if err != nil || h.service.ValidateCSRF(session, cookieToken, c.GetHeader("X-CSRF-Token")) != nil {
			writeError(c, http.StatusForbidden, ErrInvalidCSRF.Error())
			c.Abort()
			return
		}
		c.Next()
	}
}

func (h *Handler) cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next()
			return
		}
		if _, allowed := h.allowedOrigins[origin]; !allowed {
			writeError(c, http.StatusForbidden, "origin not allowed")
			c.Abort()
			return
		}

		header := c.Writer.Header()
		header.Set("Access-Control-Allow-Origin", origin)
		header.Set("Access-Control-Allow-Credentials", "true")
		header.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		header.Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token")
		header.Add("Vary", "Origin")

		if c.Request.Method == http.MethodOptions {
			c.Status(http.StatusNoContent)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (h *Handler) setAuthenticationCookies(c *gin.Context, result AuthResult) {
	maxAge := int(time.Until(result.ExpiresAt).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	h.setSameSite(c)
	c.SetCookie(sessionCookieName, result.SessionToken, maxAge, "/", "", h.cookieSecure, true)
	c.SetCookie(csrfCookieName, result.CSRFToken, maxAge, "/", "", h.cookieSecure, false)
}

func (h *Handler) clearAuthenticationCookies(c *gin.Context) {
	h.setSameSite(c)
	c.SetCookie(sessionCookieName, "", -1, "/", "", h.cookieSecure, true)
	c.SetCookie(csrfCookieName, "", -1, "/", "", h.cookieSecure, false)
}

func (h *Handler) setSameSite(c *gin.Context) {
	if h.cookieSecure {
		c.SetSameSite(http.SameSiteNoneMode)
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
}

func (h *Handler) writeServiceError(c *gin.Context, err error) {
	var validationError *ValidationError
	switch {
	case errors.As(err, &validationError):
		writeError(c, http.StatusBadRequest, validationError.Error())
	case errors.Is(err, ErrEmailExists):
		writeError(c, http.StatusConflict, ErrEmailExists.Error())
	case errors.Is(err, ErrInvalidCredentials):
		writeError(c, http.StatusUnauthorized, ErrInvalidCredentials.Error())
	case errors.Is(err, ErrUnauthenticated):
		writeError(c, http.StatusUnauthorized, ErrUnauthenticated.Error())
	default:
		writeError(c, http.StatusInternalServerError, "internal server error")
	}
}

func authenticatedSession(c *gin.Context) AuthenticatedSession {
	value, exists := c.Get(sessionContextKey)
	if !exists {
		panic("authenticated session missing from Gin context")
	}
	return value.(AuthenticatedSession)
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
