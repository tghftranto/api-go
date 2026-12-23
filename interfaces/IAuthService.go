package interfaces

import (
	"api-go/dto"
	"context"
)

type IAuthService interface {
	Auth(ctx context.Context, d dto.AuthRequest) (status bool, statusCode string, message string, r dto.AuthResponse)
}
