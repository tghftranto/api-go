package interfaces

import (
	"api-go/dto"
	"context"
)

type IRefreshTokenService interface {
	RefreshToken(ctx context.Context, d dto.RefreshTokenRequest) (status bool, statusCode string, message string, r dto.RefreshTokenResponse)
}
