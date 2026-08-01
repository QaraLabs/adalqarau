package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

const (
	E2EAuthulaMetadataKey       = "adalqarau_e2e_principal"
	E2EPrincipalName            = "E2E test principal"
	E2ELoginLockKey       int64 = 0x4532454C4F47494E
	E2ELifecycleLockKey   int64 = 0x455253C5C6A8D54C
)

var ErrInvalidE2ECredentials = errors.New("invalid e2e credentials")
var e2eUsernamePattern = regexp.MustCompile(`^[a-z][a-z0-9._-]{2,63}$`)

type PasswordVerifier interface {
	Verify(password, encoded string) bool
}

type E2EPrincipal = authmodel.E2EPrincipal
type E2ESessionPrincipal = authmodel.E2ESessionPrincipal

func (s *Service) AuthenticateE2E(
	ctx context.Context,
	expectedUserID int32,
	username string,
	password string,
	dummyHash string,
	verifier PasswordVerifier,
) (E2EPrincipal, error) {
	principal, lookupErr := s.GetE2EPrincipalByUsername(ctx, username)
	hash := dummyHash
	validPrincipal := lookupErr == nil
	if validPrincipal {
		hash = principal.PasswordHash
		validPrincipal = validateE2EPrincipal(principal, expectedUserID, true) == nil
	}
	passwordValid := verifier != nil && verifier.Verify(password, hash)
	if !validPrincipal || !passwordValid {
		return E2EPrincipal{}, ErrInvalidE2ECredentials
	}
	return principal, nil
}

func (s *Service) ValidateE2EPrincipal(
	ctx context.Context,
	expectedUserID int32,
) (E2EPrincipal, error) {
	if s.e2e == nil {
		return E2EPrincipal{}, fmt.Errorf("get e2e principal: repository is unavailable")
	}
	principal, err := s.e2e.GetE2EPrincipalByAppUserID(ctx, expectedUserID)
	if err != nil {
		return E2EPrincipal{}, fmt.Errorf("get e2e principal: %w", err)
	}
	if validationErr := validateE2EPrincipal(principal, expectedUserID, true); validationErr != nil {
		return E2EPrincipal{}, validationErr
	}
	return principal, nil
}

func (s *Service) GetE2EPrincipalByUsername(
	ctx context.Context,
	username string,
) (E2EPrincipal, error) {
	if s.e2e == nil {
		return E2EPrincipal{}, fmt.Errorf("get e2e principal by username: repository is unavailable")
	}
	principal, err := s.e2e.GetE2EPrincipalByUsername(ctx, normalizeE2EUsername(username))
	if err != nil {
		return E2EPrincipal{}, fmt.Errorf("get e2e principal by username: %w", err)
	}
	return principal, nil
}

func (s *Service) GetE2EPrincipalByAuthulaUserID(
	ctx context.Context,
	authulaUserID string,
) (E2EPrincipal, error) {
	if s.e2e == nil {
		return E2EPrincipal{}, fmt.Errorf("get e2e principal by authula user ID: repository is unavailable")
	}
	principal, err := s.e2e.GetE2EPrincipalByAuthulaUserID(ctx, authulaUserID)
	if err != nil {
		return E2EPrincipal{}, fmt.Errorf("get e2e principal by authula user ID: %w", err)
	}
	return principal, nil
}

func (s *Service) GetE2ESessionPrincipal(
	ctx context.Context,
	authulaSessionID string,
) (E2ESessionPrincipal, error) {
	if s.e2e == nil {
		return E2ESessionPrincipal{}, fmt.Errorf("get e2e session principal: repository is unavailable")
	}
	principal, err := s.e2e.GetE2ESessionPrincipal(ctx, authulaSessionID)
	if err != nil {
		return E2ESessionPrincipal{}, fmt.Errorf("get e2e session principal: %w", err)
	}
	return principal, nil
}

func (s *Service) IsE2EAuthulaUser(ctx context.Context, authulaUserID string) (bool, error) {
	_, err := s.GetE2EPrincipalByAuthulaUserID(ctx, authulaUserID)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, authmodel.ErrUserNotFound) {
		return false, nil
	}
	return false, err
}

func ValidateE2ESessionPrincipal(
	principal E2ESessionPrincipal,
	expectedUserID int32,
	authulaUserID string,
	authulaSessionID string,
	now time.Time,
) error {
	if err := validateE2EPrincipal(principal.E2EPrincipal, expectedUserID, true); err != nil {
		return err
	}
	if principal.AuthulaUserID != authulaUserID || principal.AuthulaSessionID != authulaSessionID {
		return fmt.Errorf("e2e session binding mismatch")
	}
	if principal.SessionCredentialVersion != principal.CredentialVersion {
		return fmt.Errorf("e2e session credential version is stale")
	}
	if !now.Before(principal.SessionExpiresAt) {
		return fmt.Errorf("e2e session provenance expired")
	}
	if _, err := uuid.Parse(principal.RunID); err != nil {
		return fmt.Errorf("e2e session run ID is invalid")
	}
	return nil
}

func IsMarkedE2EAuthulaMetadata(metadata any) bool {
	values, ok := metadata.(map[string]any)
	if !ok {
		var encoded []byte
		switch typed := metadata.(type) {
		case json.RawMessage:
			encoded = typed
		case []byte:
			encoded = typed
		default:
			return false
		}
		if json.Unmarshal(encoded, &values) != nil {
			return false
		}
	}
	marked, ok := values[E2EAuthulaMetadataKey].(bool)
	return ok && marked
}

func validateE2EPrincipal(
	principal E2EPrincipal,
	expectedUserID int32,
	requireEnabled bool,
) error {
	if expectedUserID <= 0 || principal.User.ID != expectedUserID {
		return fmt.Errorf("e2e principal binding mismatch")
	}
	if !e2eUsernamePattern.MatchString(principal.User.Username) {
		return fmt.Errorf("e2e principal username mismatch")
	}
	if principal.User.Provider != authmodel.ProviderE2E ||
		principal.User.GoogleSub != "" || principal.User.GoogleEmail != "" {
		return fmt.Errorf("e2e principal provider mismatch")
	}
	if strings.TrimSpace(principal.AuthulaUserID) == "" ||
		strings.TrimSpace(principal.PasswordHash) == "" || principal.CredentialVersion <= 0 {
		return fmt.Errorf("e2e credential is incomplete")
	}
	if requireEnabled && !principal.Enabled {
		return fmt.Errorf("e2e credential is disabled")
	}
	if principal.User.Name != E2EPrincipalName {
		return fmt.Errorf("e2e principal name mismatch")
	}
	if len(principal.User.Roles) != 1 || principal.User.Roles[0] != authmodel.UserRoleAdmin {
		return fmt.Errorf("e2e principal must have only the admin role")
	}
	if !sameRegions(principal.User.Regions, region.AllConcreteRegions()) {
		return fmt.Errorf("e2e principal region scope mismatch")
	}
	if principal.User.TelegramConnected {
		return fmt.Errorf("e2e principal must not have telegram connected")
	}
	return nil
}

func sameRegions(left, right region.Regions) bool {
	leftIDs := left.ToInt32s()
	rightIDs := right.ToInt32s()
	slices.Sort(leftIDs)
	slices.Sort(rightIDs)
	return slices.Equal(leftIDs, rightIDs)
}

func normalizeE2EUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}
