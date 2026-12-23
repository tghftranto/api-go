package repository

import (
	"api-go/interfaces"
	"api-go/model"
	"context"
	"database/sql"
	"errors"
)

type UserRepository struct {
}

func NewUserRepository() interfaces.IUserRepository {
	return &UserRepository{}
}

// GetUserByCode implements [interfaces.IUserRepository].
func (c *UserRepository) GetUserById(ctx context.Context, tx *sql.Tx, id int64) (data model.User, status bool, statusCode string, message string) {
	SQL := `select id, id_client, username, is_active from User where id = ?`

	err := tx.QueryRowContext(ctx, SQL, id).Scan(
		&data.Id,
		&data.Id_client,
		&data.Username,
		&data.Is_active,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return data, false, "401", "Unauthorized user"
		}
		return data, false, "500", "Terjadi kesalahan saat mengambil data user"
	}

	return data, true, "200", "Berhasil medapat data user"
}
