package entity

import "errors"

var (
	ErrEmailTaken = errors.New("email sudah terdaftar")
)
