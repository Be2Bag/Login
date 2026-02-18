package ports

import (
	"context"

	"github/be2bag/leave-management-system/internal/core/domain"
)

type AuthService interface {
	Register(ctx context.Context, username, password, confirmPassword string) (*domain.User, error)
	Login(ctx context.Context, username, password string) (string, error)
}
