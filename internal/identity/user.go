package identity

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserDisabled = errors.New("user disabled")
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	Roles        []string
	Disabled     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NormalizeEmail(value string) (string, error) {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" || len(value) > 254 {
		return "", errors.New("invalid email address")
	}
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value {
		return "", errors.New("invalid email address")
	}
	return value, nil
}

func (u User) Clone() User {
	clone := u
	clone.Roles = append([]string(nil), u.Roles...)
	return clone
}
