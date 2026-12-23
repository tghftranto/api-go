package service

import (
	"api-go/config"
	"api-go/dto"
	"api-go/helper"
	"api-go/interfaces"
	"api-go/model"
	"context"
	"database/sql"
	"os"
	"strconv"
	"time"
)

type RefreshTokenService struct {
	RefreshTokenRepository interfaces.IRefreshTokenRepository
	DB                     *sql.DB
}

func NewRefreshTokenService(RefreshTokenRepository interfaces.IRefreshTokenRepository, DB *sql.DB) interfaces.IRefreshTokenService {
	return &RefreshTokenService{
		RefreshTokenRepository: RefreshTokenRepository,
		DB:                     DB,
	}
}

// RefreshToken implements [interfaces.IRefreshTokenService].
func (s *RefreshTokenService) RefreshToken(ctx context.Context, d dto.RefreshTokenRequest) (status bool, statusCode string, message string, r dto.RefreshTokenResponse) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, "500", "Terjadi Kesalahan", r
	}
	defer tx.Rollback()

	if d.Refresh_token == "" {
		return false, "400", "Sertakan refresh token yang ingin di refresh pada body", r
	}

	hashToken := helper.HashRefreshToken(d.Refresh_token)

	refresh_token, status, statusCode, message := s.RefreshTokenRepository.GetRefreshToken(ctx, tx, hashToken)

	if !status {
		return status, statusCode, message, r
	}

	if refresh_token.Is_revoked == 1 {
		return false, "422", "Refresh token sudah tidak aktif", r
	}

	status_revoked, statusCode_revoked, message_revoked := s.RefreshTokenRepository.RevokeRefreshToken(ctx, tx, refresh_token.Id, "Refresed")

	if !status_revoked {
		return status_revoked, statusCode_revoked, message_revoked, r
	}

	if !time.Now().Before(refresh_token.Expired_date) {
		return false, "400", "Refresh token sudah expired", r
	}

	logData, ok := helper.GetLogContext(ctx)

	var id_client_log, id_client_key_log, id_user_log sql.NullInt64
	var kid_log sql.NullString

	if ok {
		id_client_log = sql.NullInt64{
			Int64: logData.IDClient,
			Valid: logData.IDClient != 0,
		}

		id_client_key_log = sql.NullInt64{
			Int64: logData.IDClientKey,
			Valid: logData.IDClientKey != 0,
		}

		id_user_log = sql.NullInt64{
			Int64: logData.IDUser,
			Valid: logData.IDUser != 0,
		}

		kid_log = sql.NullString{
			String: logData.Kid,
			Valid:  logData.Kid != "",
		}
	} else {
		return false, "401", "Unauthorized context", r
	}

	if !id_user_log.Valid ||
		refresh_token.Id_user != id_user_log.Int64 ||
		!id_client_log.Valid ||
		refresh_token.Id_client != id_client_log.Int64 ||
		!id_client_key_log.Valid ||
		refresh_token.Id_client_key != id_client_key_log.Int64 {
		return false, "401", "Unauthorized refresh token", r
	}

	client, status, statusCode, message := s.RefreshTokenRepository.GetClientById(ctx, tx, refresh_token.Id_client)

	if !status {
		return false, statusCode, message, r
	}

	client_key, status, statusCode, message := s.RefreshTokenRepository.GetClientKeyById(ctx, tx, refresh_token.Id_client_key)

	if !status {
		return false, statusCode, message, r
	}

	if !kid_log.Valid || client_key.Kid != kid_log.String {
		return false, "401", "Unauthorized refresh token", r
	}

	user, status, statusCode, message := s.RefreshTokenRepository.GetUserById(ctx, tx, refresh_token.Id_user)

	if !status {
		return false, statusCode, message, r
	}

	if err := config.LoadEnv(); err != nil {
		return false, "500", "Env tidak di temukan", r
	}

	pathPrivateKey := os.Getenv("SERVER_PRIVATE_KEY_PATH")

	privateKey, err := helper.LoadPrivateKey(pathPrivateKey)

	if err != nil {
		return false, "500", "Gagal load private key", r
	}

	expiredAt := time.Now().Add(time.Duration(client.Access_token_exp) * time.Second)

	access_token, err := helper.GenerateAccessToken(client_key.Kid, refresh_token.Id_user, privateKey, expiredAt)

	if err != nil {
		return false, "500", "Gagal membuat token", r
	}

	refresh_token_new, refresh_token_hased, err := helper.GenerateRefreshToken()

	if err != nil {
		return false, "500", "Gagal membuat refresh token", r
	}

	refreshExpiredAt := time.Now().Add(time.Duration(client.Refresh_token_exp) * time.Second)

	dataRefreshToken := model.Api_refresh_token{
		Id_client:     client.Id,
		Id_client_key: client_key.Id,
		Id_user:       refresh_token.Id_user,
		Refresh_token: refresh_token_hased,
		Is_revoked:    0,
		Expired_date:  refreshExpiredAt,
		Create_user:   user.Username,
		Create_date:   time.Now(),
	}

	_, statusInsertTrefreshToken, statusCode, message := s.RefreshTokenRepository.InsertRefreshToken(ctx, tx, dataRefreshToken)

	if !statusInsertTrefreshToken {
		return statusInsertTrefreshToken, statusCode, message, r
	}

	if err := tx.Commit(); err != nil {
		return false, "500", "Gagal commit", r
	}

	data_response := dto.RefreshTokenResponse{
		Access_token:       access_token,
		Token_type:         "Bearer",
		Expires_in:         strconv.FormatInt(int64(client.Access_token_exp), 10),
		Refresh_token:      refresh_token_new,
		Refresh_expired_at: refreshExpiredAt,
	}

	return true, "200", "Berhasil refresh token", data_response
}
