package repository

import (
	"encoding/json"
	"strings"

	"app/internal/models"
	"app/internal/storage"
)

type JSONUserRepository struct {
	store *storage.JSONStore
}

func NewJSONUserRepository(store *storage.JSONStore) *JSONUserRepository {
	return &JSONUserRepository{store: store}
}

func (r *JSONUserRepository) Create(user models.User) error {
	return r.store.UpdateWith(func(raw []byte) ([]byte, error) {
		var users []models.User
		if err := json.Unmarshal(raw, &users); err != nil {
			return nil, err
		}

		targetEmail := strings.ToLower(strings.TrimSpace(user.Email))
		for _, u := range users {
			if strings.EqualFold(u.Email, targetEmail) {
				return nil, ErrUserExists
			}
		}

		users = append(users, user)
		return json.Marshal(users)
	})
}

func (r *JSONUserRepository) FindByEmail(email string) (*models.User, error) {
	var users []models.User
	err := r.store.ReadInto(&users)
	if err != nil {
		return nil, err
	}

	target := strings.ToLower(strings.TrimSpace(email))
	for i := range users {
		if strings.EqualFold(users[i].Email, target) {
			u := users[i]
			return &u, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *JSONUserRepository) FindByID(id string) (*models.User, error) {
	var users []models.User
	err := r.store.ReadInto(&users)
	if err != nil {
		return nil, err
	}

	for i := range users {
		if users[i].ID == id {
			u := users[i]
			return &u, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *JSONUserRepository) List() ([]models.User, error) {
	var users []models.User
	if err := r.store.ReadInto(&users); err != nil {
		return nil, err
	}
	return users, nil
}
