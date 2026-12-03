package entity

import "errors"

var (
	ErrEmailTaken         = errors.New("email sudah terdaftar")
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrInvalidOTP         = errors.New("kode OTP tidak valid atau sudah kedaluwarsa")
	ErrInvalidToken       = errors.New("token tidak valid atau sudah kedaluwarsa")
	ErrAccountPending     = errors.New("akun belum aktif, selesaikan aktivasi Google Authenticator terlebih dahulu")
	ErrUserNotFound       = errors.New("pengguna tidak ditemukan")
	ErrAlreadyVerified    = errors.New("2FA sudah diaktifkan untuk akun ini")
	ErrTooManyRequests    = errors.New("terlalu banyak percobaan, coba lagi nanti")
)
