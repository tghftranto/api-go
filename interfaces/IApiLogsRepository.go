package interfaces

import (
	"api-go/model"
	"context"
	"database/sql"
)

type IApiLogsRepository interface {
	Insert(ctx context.Context, tx *sql.Tx, d model.Api_logs) (int64, bool, string, string)
}
