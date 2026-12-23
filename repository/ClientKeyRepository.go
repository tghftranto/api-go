package repository

import (
	"api-go/interfaces"
	"api-go/model"
	"context"
	"database/sql"
	"errors"
)

type ClientKeyRepository struct {
}

func NewClientKeyRepository() interfaces.IClientKeyRepository {
	return &ClientKeyRepository{}
}

func (c *ClientKeyRepository) GetClientKeyByChannel(ctx context.Context, tx *sql.Tx, client_code string) (data model.Client_key, status bool, statusCode string, message string) {
	SQL := `select id, id_client, kid, channel_id, is_active from client_key where channel_id = ?`

	err := tx.QueryRowContext(ctx, SQL, client_code).Scan(
		&data.Id,
		&data.Id_client,
		&data.Kid,
		&data.Channel_id,
		&data.Is_active,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return data, false, "403", "CHANNEL-ID tidak terdaftar"
		}
		return data, false, "500", "Terjadi kesalahan saat mengambil data channel"
	}

	return data, true, "200", "Berhasil medapat data channel"
}
