package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRefreshTokenIsUniqueAndHashesDeterministically(t *testing.T) {
	raw1, hash1, err := GenerateRefreshToken()
	require.NoError(t, err)
	raw2, hash2, err := GenerateRefreshToken()
	require.NoError(t, err)

	assert.NotEqual(t, raw1, raw2)
	assert.NotEqual(t, hash1, hash2)
	assert.NotEqual(t, raw1, hash1, "hash must not equal the raw token")

	// The hash must be reproducible from the raw value (needed for
	// indexed DB lookup by hash on every refresh/logout call).
	assert.Equal(t, hash1, HashRefreshToken(raw1))
	assert.Equal(t, hash2, HashRefreshToken(raw2))
}
