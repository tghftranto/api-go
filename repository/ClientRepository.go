package repository

import (
	"api-go/interfaces"
	"api-go/model"
	"context"
	"database/sql"
	"errors"
)

type ClientRepository struct {
}

func NewClientRepository() interfaces.IClientRepository {
	return &ClientRepository{}
}

// GetClientByCode implements [interfaces.IClientRepository].
func (c *ClientRepository) GetClientByCode(ctx context.Context, tx *sql.Tx, client_code string) (data model.Client, status bool, statusCode string, message string) {
	SQL := `select id, client_code,client_secret,is_active from client where client_code = ?`

	err := tx.QueryRowContext(ctx, SQL, client_code).Scan(
		&data.Id,
		&data.Client_code,
		&data.Client_secret,
		&data.Is_active,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return data, false, "403", "X-PARTNER-ID tidak terdaftar"
		}
		return data, false, "500", "Terjadi kesalahan saat mengambil data partner"
	}

	return data, true, "200", "Berhasil medapat data partner"
}
