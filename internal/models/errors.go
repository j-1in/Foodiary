package models

import (
	"errors"
)

var (
	ErrNoRecord = errors.New("models: no matching record found")

	// Error when user logins with incorrect email address or password
	ErrInvalidCredentials = errors.New("models: invalid credentials")

	// Error when user tries to signup with an email address already in use
	ErrDuplicateEmail = errors.New("models: duplicate email")
)
