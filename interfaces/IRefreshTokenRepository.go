package interfaces

import (
	"api-go/model"
	"context"
	"database/sql"
)

type IRefreshTokenRepository interface {
	GetRefreshToken(ctx context.Context, tx *sql.Tx, refresh_token string) (data model.Api_refresh_token, status bool, statusCode string, message string)
	RevokeRefreshToken(ctx context.Context, tx *sql.Tx, id int64, reason string) (status bool, statusCode string, message string)
	InsertRefreshToken(ctx context.Context, tx *sql.Tx, d model.Api_refresh_token) (id int64, status bool, statusCode string, message string)
	GetClientById(ctx context.Context, tx *sql.Tx, id int64) (data model.Client, status bool, statusCode string, message string)
	GetClientKeyById(ctx context.Context, tx *sql.Tx, id int64) (data model.Client_key, status bool, statusCode string, message string)
	GetUserById(ctx context.Context, tx *sql.Tx, id int64) (data model.User, status bool, statusCode string, message string)
}
