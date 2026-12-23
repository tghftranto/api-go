package interfaces

import (
	"api-go/model"
	"context"
	"database/sql"
)

type IClientKeyRepository interface {
	GetClientKeyByChannel(ctx context.Context, tx *sql.Tx, Channel_id string) (data model.Client_key, status bool, statusCode string, message string)
}
