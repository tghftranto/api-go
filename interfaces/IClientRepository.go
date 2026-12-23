package interfaces

import (
	"api-go/model"
	"context"
	"database/sql"
)

type IClientRepository interface {
	GetClientByCode(ctx context.Context, tx *sql.Tx, client_code string) (data model.Client, status bool, statusCode string, message string)
}
