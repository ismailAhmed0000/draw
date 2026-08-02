package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIssueAndParseAccessToken(t *testing.T) {
	userID := uuid.New()
	token, err := IssueAccessToken("test-secret", userID, 15*time.Minute)
	require.NoError(t, err)

	gotID, err := ParseAccessToken("test-secret", token)
	require.NoError(t, err)
	assert.Equal(t, userID, gotID)
}

func TestParseAccessTokenRejectsWrongSecret(t *testing.T) {
	token, err := IssueAccessToken("secret-a", uuid.New(), 15*time.Minute)
	require.NoError(t, err)

	_, err = ParseAccessToken("secret-b", token)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestParseAccessTokenRejectsExpiredToken(t *testing.T) {
	token, err := IssueAccessToken("test-secret", uuid.New(), -1*time.Minute)
	require.NoError(t, err)

	_, err = ParseAccessToken("test-secret", token)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestParseAccessTokenRejectsGarbage(t *testing.T) {
	_, err := ParseAccessToken("test-secret", "not-a-jwt")
	assert.ErrorIs(t, err, ErrInvalidToken)
}
