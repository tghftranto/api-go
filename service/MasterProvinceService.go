package service

import (
	"api-go/dto"
	"api-go/interfaces"
	"context"
	"database/sql"
)

type MasterProvinceService struct {
	MasterProvinceRepository interfaces.IMasterProvinceRepository
	DB                       *sql.DB
}

func NewMasterProvinceService(MasterProvinceRepository interfaces.IMasterProvinceRepository, DB *sql.DB) interfaces.IMasterProvinceService {
	return &MasterProvinceService{
		MasterProvinceRepository: MasterProvinceRepository,
		DB:                       DB,
	}
}

// GetAll implements [interfaces.IMasterProvinceService].
func (m *MasterProvinceService) GetAll(ctx context.Context) (status bool, statusCode string, message string, r []dto.MasterProvinceResponse) {
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, "500", "Terjadi Kesalahan", r
	}
	defer tx.Rollback()

	provinces, status, statusCode, message := m.MasterProvinceRepository.GetAllProvince(ctx, tx)

	if !status {
		return status, statusCode, message, r
	}

	dataResponse := make([]dto.MasterProvinceResponse, 0, len(provinces))

	for _, province := range provinces {
		dataResponse = append(dataResponse, dto.MasterProvinceResponse{
			Kode_provinsi: province.Code,
			Nama_provinsi: province.Name,
			Is_active:     province.Is_active,
		})
	}

	if err := tx.Commit(); err != nil {
		return false, "500", "Gagal commit transaksi", r
	}

	return true, "200", "Berhasil", dataResponse
}
