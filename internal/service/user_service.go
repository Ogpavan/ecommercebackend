package service

import (
	"app/internal/models"
	"app/internal/repository"
)

type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) GetByID(id string) (*models.User, error) {
	return s.userRepo.FindByID(id)
}

func (s *UserService) List() ([]models.User, error) {
	return s.userRepo.List()
}
