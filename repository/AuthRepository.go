package repository

import (
	"api-go/interfaces"
	"api-go/model"
	"context"
	"database/sql"
	"errors"
	"time"
)

type AuthRepository struct {
}

func NewAuthRepository() interfaces.IAuthRepository {
	return &AuthRepository{}
}

// GetUserByUsername implements [interfaces.IAuthRepository].
func (a *AuthRepository) GetUserByUsername(ctx context.Context, tx *sql.Tx, username string) (data model.User, status bool, statusCode string, message string) {
	SQL := "select id,username,password,expired_at,is_active,is_locked from user where username = ?"
	rows, err := tx.QueryContext(ctx, SQL, username)

	if err != nil {
		return data, false, "500", "Terjadi kesalahan saat mengambil data user"
	}
	defer rows.Close()

	if rows.Next() {
		err := rows.Scan(&data.Id, &data.Username, &data.Password, &data.Expired_at, &data.Is_active, &data.Is_locked)
		if err != nil {
			return data, false, "500", "Terjadi kesalahan saat membaca data user"
		}

		if data.Is_active != 1 {
			return data, false, "400", "User sudah tidak aktif"
		}

		if data.Expired_at.Format("yyyy-MM-dd") < time.Now().Format("yyyy-MM-dd") {
			return data, false, "400", "User sudah expired"
		}

		if data.Is_locked == 1 {
			return data, false, "400", "User sedang di lock"
		}

		return data, true, "200", "Berhasil mendapatkan data user"
	}

	if err := rows.Err(); err != nil {
		return data, false, "500", "Terjadi kesalahan saat membaca hasil query"
	}

	return data, false, "404", "User tidak ditemukan"
}

func (a *AuthRepository) GetClientKey(ctx context.Context, tx *sql.Tx, kid string) (data map[string]interface{}, status bool, statusCode string, message string) {
	SQL := `select 
			client_key.id,
			client_key.id_client,
			client_key.kid,
			client_key.key_file,
			client_key.is_auto_refresh_token,
			client_key.is_refresh,
			client_key.is_active, 
			client.client_code,
			client.is_active as is_active_client,
			client.access_token_exp,
			client.refresh_token_exp
			from client_key 
			join client on client_key.id_client=client.id
			where client_key.kid = ?`
	rows, err := tx.QueryContext(ctx, SQL, kid)

	if err != nil {
		return data, false, "500", "Terjadi kesalahan saat mengambil data client"
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, false, "500", "Gagal membaca kolom"
	}

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, false, "500", "Gagal membaca hasil query"
		}
		return nil, false, "404", "Client tidak ditemukan"
	}

	values := make([]interface{}, len(columns))
	scanArgs := make([]interface{}, len(columns))

	for i := range values {
		scanArgs[i] = &values[i]
	}

	if err := rows.Scan(scanArgs...); err != nil {
		return nil, false, "500", "Gagal membaca data client"
	}

	data = make(map[string]interface{})

	for i, column := range columns {
		data[column] = values[i]
	}

	if data["is_active"].(int64) != 1 || data["is_active_client"].(int64) != 1 {
		return nil, false, "400", "Client sudah tidak aktif"
	}

	return data, true, "200", "Berhasil mendapatkan data client"
}

func (a *AuthRepository) UpdateAttemp(ctx context.Context, tx *sql.Tx, username string) (status bool, statusCode string, message string) {

	SQL := `
        SELECT id, login_attemp, is_locked
        FROM user
        WHERE username = ?
    `

	user := model.User{}

	err := tx.QueryRowContext(ctx, SQL, username).Scan(
		&user.Id,
		&user.Login_attemp,
		&user.Is_locked,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, "404", "User tidak ditemukan"
		}

		// log.Printf("Error mengambil data user: %v", err)
		return false, "500", "Terjadi kesalahan saat mengambil data user"
	}

	if user.Is_locked == 1 {
		return false, "403", "User terkunci"
	}

	var SQL_UPDATE string
	var args []interface{}

	if user.Login_attemp < 3 {
		SQL_UPDATE = `
            UPDATE user
            SET login_attemp = ?
            WHERE id = ?
        `
		args = []interface{}{user.Login_attemp + 1, user.Id}
	} else {
		SQL_UPDATE = `
            UPDATE user
            SET is_locked = 1
            WHERE id = ?
        `
		args = []interface{}{user.Id}
	}

	_, err = tx.ExecContext(ctx, SQL_UPDATE, args...)

	if err != nil {
		// log.Printf("Error update attempt user: %v", err)
		return false, "500", "Terjadi kesalahan saat update data user"
	}

	return true, "200", "Berhasil update data"
}

func (a *AuthRepository) UpdateLastLogin(ctx context.Context, tx *sql.Tx, username string) (status bool, statusCode string, message string) {
	SQL_UPDATE := "update user set last_login_date = ?, last_update_date = ?, last_update_user = ?, login_attemp = 0 where username = ?"
	_, err := tx.ExecContext(ctx, SQL_UPDATE, time.Now(), time.Now(), username, username)

	if err != nil {
		// log.Printf("Error : %v", err)
		return false, "400", "Terjadi kesalahan saat update data user (last_login)"
	}

	return true, "201", "Berhasil update data"
}

func (a *AuthRepository) InsertRefreshToken(ctx context.Context, tx *sql.Tx, d model.Api_refresh_token) (id int64, status bool, statusCode string, message string) {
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
