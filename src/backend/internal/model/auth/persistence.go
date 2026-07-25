package auth

import (
	"errors"
	"time"
)

var ErrUserNotFound = errors.New("user not found")

type E2EPrincipal struct {
	User              User
	AuthulaUserID     string
	PasswordHash      string
	Enabled           bool
	CredentialVersion int64
}

type E2ESessionPrincipal struct {
	E2EPrincipal
	AuthulaSessionID         string
	RunID                    string
	SessionCredentialVersion int64
	SessionExpiresAt         time.Time
}
