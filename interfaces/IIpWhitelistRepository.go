package interfaces

import (
	"context"
	"database/sql"
)

type IIpWhitelistRepository interface {
	CheckAllowIP(ctx context.Context, tx *sql.Tx, kid string, ip string) (id_client int64, id_client_key int64, status bool, statusCode string, message string)
}
