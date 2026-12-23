package repository

import (
	"api-go/interfaces"
	"api-go/model"
	"context"
	"database/sql"
)

type MasterProvinceRepository struct {
}

func NewMasterProvinceRepository() interfaces.IMasterProvinceRepository {
	return &MasterProvinceRepository{}
}

// GetAllProvince implements [interfaces.IMasterProvinceRepository].
func (m *MasterProvinceRepository) GetAllProvince(ctx context.Context, tx *sql.Tx) (data []model.Master_province, status bool, statusCode string, message string) {
	SQL := "select code, name, is_active from master_province"
	rows, err := tx.QueryContext(ctx, SQL)

	if err != nil {
		// log.Printf("error : %v", err)
		return data, false, "500", "Terjadi kesalahan saat mengambil data provinsi"
	}
	defer rows.Close()

	for rows.Next() {
		province := model.Master_province{}
		err := rows.Scan(&province.Code, &province.Name, &province.Is_active)
		if err != nil {
			return data, false, "500", "Terjadi kesalahan saat membaca data provinsi"
		}
		data = append(data, province)
	}

	if err := rows.Err(); err != nil {
		return data, false, "500", "Terjadi kesalahan saat membaca hasil query"
	}

	if len(data) == 0 {
		return data, false, "404", "Provinsi tidak ditemukan"
	}

	return data, true, "200", "Berhasil mendapatkan data provinsi"
}
