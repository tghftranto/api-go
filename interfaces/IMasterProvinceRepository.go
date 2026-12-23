package interfaces

import (
	"api-go/model"
	"context"
	"database/sql"
)

type IMasterProvinceRepository interface {
	GetAllProvince(ctx context.Context, tx *sql.Tx) (data []model.Master_province, status bool, statusCode string, message string)
}
