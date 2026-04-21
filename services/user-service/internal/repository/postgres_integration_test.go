//go:build integration

package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Requires Postgres with migrations applied. Example:
//
//	export USER_SERVICE_INTEGRATION_DB_URL='postgres://user:password@localhost:5432/crypto_db?sslmode=disable'
//	go test -tags=integration ./internal/repository/...
func TestPostgresUserRepository_roundTrip(t *testing.T) {
	dsn := os.Getenv("USER_SERVICE_INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("USER_SERVICE_INTEGRATION_DB_URL not set; skipping integration test")
	}

	ctx := context.Background()
	pool, err := db.NewPostgresPool(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() { pool.Close() })

	repo := NewPostgresUserRepository(pool)
	email := "integration-test@example.com"
	now := time.Now().UTC()

	_, _ = pool.Exec(ctx, `DELETE FROM users WHERE email = $1`, email)

	u := &model.User{
		Email:        email,
		PasswordHash: "hash",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, repo.Create(ctx, u))
	assert.NotZero(t, u.ID)

	got, err := repo.GetByEmail(ctx, email)
	require.NoError(t, err)
	assert.Equal(t, email, got.Email)
	assert.Equal(t, "", got.DisplayName)

	u.DisplayName = "Integration User"
	u.UpdatedAt = time.Now().UTC()
	require.NoError(t, repo.Update(ctx, u))

	byID, err := repo.GetByID(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, "Integration User", byID.DisplayName)
}
