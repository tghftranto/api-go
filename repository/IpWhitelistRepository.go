package repository

import (
	"api-go/interfaces"
	"context"
	"database/sql"
	"errors"
)

type IpWhitelistRepository struct {
}

func NewIpWhitelistRepository() interfaces.IIpWhitelistRepository {
	return &IpWhitelistRepository{}
}

// CheckAllowIP implements [interfaces.IIpWhitelistRepository].
func (i *IpWhitelistRepository) CheckAllowIP(ctx context.Context, tx *sql.Tx, kid string, ip string) (id_client int64, id_client_key int64, status bool, statusCode string, message string) {
	SQL := `
			select
			client.id as id_client,
            client_key.id as id_client_key
			from client_ip_whitelist
			join client on client.id=client_ip_whitelist.id_client
			join client_key on client.id=client_key.id_client 
			where 
			client_key.kid = ?
			and client_ip_whitelist.ip_whitelist = ? 
			and client.is_active = 1
			and client_key.is_active = 1
			and client_ip_whitelist.is_active = 1`
	err := tx.QueryRowContext(ctx, SQL, kid, ip).Scan(
		&id_client,
		&id_client_key,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, false, "403", "IP Address tidak diizinkan"
		}
		return 0, 0, false, "500", "Terjadi kesalahan saat mengambil data IP"
	}

	return id_client, id_client_key, true, "200", "IP Address diizinkan"
}
