package interfaces

import (
	"api-go/dto"
	"context"
)

type IMasterProvinceService interface {
	GetAll(ctx context.Context) (status bool, statusCode string, message string, r []dto.MasterProvinceResponse)
}
