package entity

import (
	"strings"
	"time"
)

type User struct {
	id            int64
	email         string
	password_hash string
	role          string
	created_at    time.Time
	updated_at    time.Time
}

func (u *User) Validate() error {
	u.normalize()

	if u.email == "" {
		return ErrInvalidEmail
	}
	if u.role == "" {
		return ErrInvalidRole
	}
	return nil
}

func (u *User) normalize() {
	u.email = strings.TrimSpace(u.email)
	u.role = strings.TrimSpace(u.role)
}
