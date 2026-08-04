package identity

import (
	"context"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type UserService struct {
	repo userReader
}

func NewUserService(repo userReader) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return s.repo.GetByID(ctx, id)
}
