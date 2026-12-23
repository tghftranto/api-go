package repository

import (
	"api-go/interfaces"
	"api-go/model"
	"context"
	"database/sql"
)

type ApiLogRepository struct {
}

func NewApiLogsRepository() interfaces.IApiLogsRepository {
	return &ApiLogRepository{}
}

// Insert implements [interfaces.IApiLogsRepository].
func (a *ApiLogRepository) Insert(ctx context.Context, tx *sql.Tx, d model.Api_logs) (int64, bool, string, string) {
	SQL := `
        INSERT INTO api_logs (
            id_client,
            id_client_key,
            id_user,
            http_method,
            endpoint,
            ip,
            forwarded_for,
            user_agent,
            origin,
            referer,
            request_headers,
            request_body,
            response_headers,
            response_body,
            status_code,
            duration_ms,
            created_date
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `

	result, err := tx.ExecContext(
		ctx,
		SQL,
		d.Id_client,
		d.Id_client_key,
		d.Id_user,
		d.Http_method,
		d.Endpoint,
		d.Ip,
		d.Forwarded_for,
		d.User_agent,
		d.Origin,
		d.Referer,
		d.Request_headers,
		d.Request_body,
		d.Response_headers,
		d.Response_body,
		d.Status_code,
		d.Duration,
		d.Created_date,
	)

	if err != nil {
		return 0, false, "500", "Gagal menyimpan API log"
	}

	id, err := result.LastInsertId()

	if err != nil {
		return 0, false, "500", "Gagal mengambil ID API log"
	}

	return id, true, "200", "Berhasil menyimpan API log"
}
