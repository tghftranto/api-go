package interfaces

import (
	"api-go/model"
	"context"
	"database/sql"
)

type IAuthRepository interface {
	GetUserByUsername(ctx context.Context, tx *sql.Tx, username string) (data model.User, status bool, statusCode string, message string)
	GetClientKey(ctx context.Context, tx *sql.Tx, username string) (data map[string]interface{}, status bool, statusCode string, message string)
	UpdateAttemp(ctx context.Context, tx *sql.Tx, username string) (status bool, statusCode string, message string)
	UpdateLastLogin(ctx context.Context, tx *sql.Tx, username string) (status bool, statusCode string, message string)
	InsertRefreshToken(ctx context.Context, tx *sql.Tx, d model.Api_refresh_token) (id int64, status bool, statusCode string, message string)
}
