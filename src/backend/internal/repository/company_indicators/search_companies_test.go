package company_indicators

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildCachedSearchQuery_ExactBINUsesEquality(t *testing.T) {
	t.Parallel()

	repo := &Repository{}
	sql, args := repo.buildCachedSearchQuery("123456789012", true, nil, 0, 10, 0)

	require.Contains(t, sql, "WHERE ic.bin = $1")
	assert.NotContains(t, sql, "c.bin LIKE $1")
	require.Len(t, args, 3)
	assert.Equal(t, "123456789012", args[0])
}

func TestBuildCachedSearchQuery_BINPrefixUsesLike(t *testing.T) {
	t.Parallel()

	repo := &Repository{}
	sql, args := repo.buildCachedSearchQuery("12345", true, nil, 0, 10, 0)

	require.Contains(t, sql, "c.bin LIKE $1")
	assert.False(t, strings.Contains(sql, "c.bin = $1"))
	require.Len(t, args, 3)
	assert.Equal(t, "12345%", args[0])
}
