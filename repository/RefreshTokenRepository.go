package repository

import (
	"api-go/interfaces"
	"api-go/model"
	"context"
	"database/sql"
	"errors"
	"log"
	"time"
)

type RefreshTokenRepository struct {
}

func NewRefreshTokenRepository() interfaces.IRefreshTokenRepository {
	return &RefreshTokenRepository{}
}

// GetRefreshToken implements [interfaces.IRefreshTokenRepository].
func (r *RefreshTokenRepository) GetRefreshToken(ctx context.Context, tx *sql.Tx, refresh_token string) (data model.Api_refresh_token, status bool, statusCode string, message string) {
	SQL := `
        SELECT id, id_client, id_client_key, id_user, refresh_token, is_revoked, expired_date from api_refresh_token
        WHERE refresh_token = ?
    `
	err := tx.QueryRowContext(ctx, SQL, refresh_token).Scan(
		&data.Id,
		&data.Id_client,
		&data.Id_client_key,
		&data.Id_user,
		&data.Refresh_token,
		&data.Is_revoked,
		&data.Expired_date,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return data, false, "400", "Refresh Token tidak ditemukan"
		}
		return data, false, "500", "Terjadi kesalahan saat mengambil data refresh token"
	}

	return data, true, "200", "Berhasil medapat data refresh token"
}

func (a *RefreshTokenRepository) InsertRefreshToken(ctx context.Context, tx *sql.Tx, d model.Api_refresh_token) (id int64, status bool, statusCode string, message string) {
	SQL := "insert into api_refresh_token(id_client,id_client_key,id_user,refresh_token,is_revoked,expired_date,create_date,create_user) values (?,?,?,?,?,?,?,?)"
	result, err := tx.ExecContext(ctx, SQL, d.Id_client, d.Id_client_key, d.Id_user, d.Refresh_token, d.Is_revoked, d.Expired_date, d.Create_date, d.Create_user)
	if err != nil {
		return 0, false, "400", "Terjadi kesalahan input data refresh token"
	}

	id, err_id := result.LastInsertId()

	if err_id != nil {
		return 0, false, "400", "Terjadi kesalahan input data refresh token"
	}

	return int64(id), true, "201", "Berhasil input data refresh token"
}

func (a *RefreshTokenRepository) RevokeRefreshToken(ctx context.Context, tx *sql.Tx, id int64, reason string) (status bool, statusCode string, message string) {
	SQL_UPDATE := "update api_refresh_token set is_revoked = 1, revoked_date = ?, revoked_reason = ? where id = ?"
	_, err := tx.ExecContext(ctx, SQL_UPDATE, time.Now(), reason, id)

	if err != nil {
		// log.Printf("error : %v", err)
		return false, "400", "Terjadi kesalahan saat update data user (last_login)"
	}

	return true, "201", "Berhasil update data"
}

func (r *RefreshTokenRepository) GetClientById(ctx context.Context, tx *sql.Tx, id int64) (data model.Client, status bool, statusCode string, message string) {
	SQL := `
        SELECT id, client_code, id_level, client_type, client_secret, access_token_exp, refresh_token_exp, is_active from client
        WHERE id = ? and is_active=1
    `
	err := tx.QueryRowContext(ctx, SQL, id).Scan(
		&data.Id,
		&data.Client_code,
		&data.Id_level,
		&data.Client_type,
		&data.Client_secret,
		&data.Access_token_exp,
		&data.Refresh_token_exp,
		&data.Is_active,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return data, false, "400", "Client tidak ditemukan"
		}
		log.Printf("error : %v", err)
		return data, false, "500", "Terjadi kesalahan saat mengambil data Client"
	}

	return data, true, "200", "Berhasil medapat data client"
}

func (r *RefreshTokenRepository) GetClientKeyById(ctx context.Context, tx *sql.Tx, id int64) (data model.Client_key, status bool, statusCode string, message string) {
	SQL := `
        SELECT id, channel_id, kid, is_refresh, is_active from client_key
        WHERE id = ? and is_active=1
    `
	err := tx.QueryRowContext(ctx, SQL, id).Scan(
		&data.Id,
		&data.Channel_id,
		&data.Kid,
		&data.Is_refresh,
		&data.Is_active,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return data, false, "400", "Client Key tidak ditemukan"
		}
		return data, false, "500", "Terjadi kesalahan saat mengambil data Client Key"
	}

	return data, true, "200", "Berhasil medapat data client Key"
}

func (r *RefreshTokenRepository) GetUserById(ctx context.Context, tx *sql.Tx, id int64) (data model.User, status bool, statusCode string, message string) {
	SQL := `
        SELECT id, username, is_locked, is_active from user
        WHERE id = ? and is_active=1 and is_locked=0
    `
	err := tx.QueryRowContext(ctx, SQL, id).Scan(
		&data.Id,
		&data.Username,
		&data.Is_locked,
		&data.Is_active,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return data, false, "400", "User tidak ditemukan"
		}
		return data, false, "500", "Terjadi kesalahan saat mengambil data User"
	}

	return data, true, "200", "Berhasil medapat data user"
}
