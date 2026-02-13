package tests

import (
	"path/filepath"
	"testing"
	"time"

	"app/internal/models"
	"app/internal/repository"
	"app/internal/storage"

	"github.com/stretchr/testify/require"
)

func TestJSONUserRepositoryReadWrite(t *testing.T) {
	store, err := storage.NewJSONStore(filepath.Join(t.TempDir(), "users.json"))
	require.NoError(t, err)

	repo := repository.NewJSONUserRepository(store)

	user := models.User{
		ID:           "9a9457a6-6a23-4708-8bc1-b529e5946698",
		Name:         "Test User",
		Email:        "test@example.com",
		PasswordHash: "hashed",
		Role:         "user",
		CreatedAt:    time.Now().UTC(),
	}

	err = repo.Create(user)
	require.NoError(t, err)

	gotByEmail, err := repo.FindByEmail("test@example.com")
	require.NoError(t, err)
	require.Equal(t, user.ID, gotByEmail.ID)

	gotByID, err := repo.FindByID(user.ID)
	require.NoError(t, err)
	require.Equal(t, user.Email, gotByID.Email)

	users, err := repo.List()
	require.NoError(t, err)
	require.Len(t, users, 1)
}
