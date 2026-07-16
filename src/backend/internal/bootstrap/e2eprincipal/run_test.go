package e2eprincipal

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseProvisionReadsPasswordOnlyFromStdin(t *testing.T) {
	t.Parallel()

	password := strings.Repeat("p", 32)
	username, gotPassword, err := parseProvision(
		[]string{"--username", "E2E.Test", "--password-stdin"},
		strings.NewReader(password+"\n"),
	)

	require.NoError(t, err)
	require.Equal(t, "e2e.test", username)
	require.Equal(t, []byte(password), gotPassword)
}

func TestParseProvisionRejectsPasswordArgument(t *testing.T) {
	t.Parallel()

	password := strings.Repeat("s", 32)
	_, _, err := parseProvision(
		[]string{"--username", "e2e.test", "--password=" + password, "--password-stdin"},
		strings.NewReader(password),
	)

	require.EqualError(t, err, "password must be supplied only through stdin")
	require.NotContains(t, err.Error(), password)
}

func TestReadPasswordRejectsUnsafeLengthsAndLineBreaks(t *testing.T) {
	t.Parallel()

	for name, password := range map[string]string{
		"too short":      strings.Repeat("s", 31),
		"too long":       strings.Repeat("l", 65),
		"embedded break": strings.Repeat("x", 16) + "\n" + strings.Repeat("x", 16),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := readPassword(strings.NewReader(password))
			require.Error(t, err)
			require.NotContains(t, err.Error(), password)
		})
	}
}

func TestParseRotateRequiresImmutablePrincipalID(t *testing.T) {
	t.Parallel()

	password := strings.Repeat("r", 32)
	principalID, gotPassword, err := parseRotate(
		[]string{"--principal-id", "42", "--password-stdin"},
		strings.NewReader(password),
	)

	require.NoError(t, err)
	require.Equal(t, int32(42), principalID)
	require.Equal(t, []byte(password), gotPassword)
}
