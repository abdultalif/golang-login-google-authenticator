package handler

import (
	"errors"
	"go-authenticator/internal/dto"
	"go-authenticator/internal/entity"
	"go-authenticator/internal/service"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	uc service.UserServiceInterface
}

type UserHandlerInterface interface {
	Register(c *gin.Context)
}

func NewUserHandler(uc service.UserServiceInterface) UserHandlerInterface {
	return &UserHandler{uc: uc}
}

// ---------- request DTO ----------

type registerRequest struct {
	Nama     string `json:"nama" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

// ---------- handlers ----------

func (h *UserHandler) Register(c *gin.Context) {
	var req registerRequest
	if !bind(c, &req) {
		return
	}
	out, err := h.uc.Register(c.Request.Context(), &dto.RegisterInput{
		Name: req.Nama, Email: req.Email, Password: req.Password,
	})
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, http.StatusCreated, "Registrasi berhasil. Scan QR Code dengan Google Authenticator, lalu kirim kode OTP pertama ke /verify-register-2fa.", out)
}

// ---------- helper ----------

func ok(c *gin.Context, status int, msg string, data any) {
	c.JSON(status, gin.H{"success": true, "message": msg, "data": data})
}

func bind(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "request tidak valid",
			"error":   strings.TrimSpace(err.Error()),
		})
		return false
	}
	return true
}

func fail(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	msg := "terjadi kesalahan pada server"
	switch {
	case errors.Is(err, entity.ErrEmailTaken), errors.Is(err, entity.ErrAlreadyVerified):
		status, msg = http.StatusConflict, err.Error()
	case errors.Is(err, entity.ErrInvalidCredentials), errors.Is(err, entity.ErrInvalidOTP), errors.Is(err, entity.ErrInvalidToken):
		status, msg = http.StatusUnauthorized, err.Error()
	case errors.Is(err, entity.ErrAccountPending):
		status, msg = http.StatusForbidden, err.Error()
	case errors.Is(err, entity.ErrUserNotFound):
		status, msg = http.StatusNotFound, err.Error()
	case errors.Is(err, entity.ErrTooManyRequests):
		status, msg = http.StatusTooManyRequests, err.Error()
	default:
		slog.Error("internal error", "path", c.FullPath(), "error", err)
	}
	c.JSON(status, gin.H{"success": false, "message": msg})
}
