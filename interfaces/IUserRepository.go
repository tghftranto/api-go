package interfaces

import (
	"api-go/model"
	"context"
	"database/sql"
)

type IUserRepository interface {
	GetUserById(ctx context.Context, tx *sql.Tx, id int64) (data model.User, status bool, statusCode string, message string)
}
