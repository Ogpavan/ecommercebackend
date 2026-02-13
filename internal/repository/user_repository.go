package repository

import (
	"errors"

	"app/internal/models"
)

var (
	ErrNotFound     = errors.New("resource not found")
	ErrUserNotFound = ErrNotFound
	ErrUserExists   = errors.New("user already exists")
)

type UserRepository interface {
	Create(user models.User) error
	FindByEmail(email string) (*models.User, error)
	FindByID(id string) (*models.User, error)
	List() ([]models.User, error)
}
