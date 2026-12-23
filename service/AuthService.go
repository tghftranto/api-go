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
	"path/filepath"
	"strconv"
	"time"
)

type AuthService struct {
	AuthRepository interfaces.IAuthRepository
	DB             *sql.DB
}

func NewAuthService(AuthRepository interfaces.IAuthRepository, DB *sql.DB) interfaces.IAuthService {
	return &AuthService{
		AuthRepository: AuthRepository,
		DB:             DB,
	}
}

// Auth implements [interfaces.IAuthService].
func (s *AuthService) Auth(ctx context.Context, d dto.AuthRequest) (status bool, statusCode string, message string, r dto.AuthResponse) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, "500", "Terjadi Kesalahan", r
	}
	defer tx.Rollback()

	kid := d.Kid
	username := d.Username

	user, status, statusCode, message := s.AuthRepository.GetUserByUsername(ctx, tx, username)

	if !status {
		return status, statusCode, message, r
	}

	if err := helper.CheckPassword(d.Password, user.Password); err != nil {
		status, statusCode, message := s.AuthRepository.UpdateAttemp(ctx, tx, username)

		if !status {
			return status, statusCode, message, r
		}

		if err := tx.Commit(); err != nil {
			return false, "500", "Gagal commit", r
		}

		return false, "401", "Username atau password salah", r
	}

	helper.SetUserLogContext(ctx, user.Id)

	client, status, statusCode, message := s.AuthRepository.GetClientKey(ctx, tx, kid)

	if !status {
		return status, statusCode, message, r
	}

	keyFileBytes, ok := client["key_file"].([]byte)
	if !ok || len(keyFileBytes) == 0 {
		return false, "500", "File public key tidak valid", r
	}
	keyFile := string(keyFileBytes)

	if err := config.LoadEnv(); err != nil {
		return false, "500", "Env tidak di temukan", r
	}

	pathPublicKey := os.Getenv("CLIENT_PUBLIC_KEY_PATH")

	publicKey := filepath.Join(pathPublicKey, keyFile)

	signature := d.Signature

	string_to_sign := string(client["kid"].([]byte)) + "|" + d.Timestamp

	sign, message := helper.VerifySignatureAuth(publicKey, string_to_sign, signature)

	if !sign {
		return false, "401", "Invalid Signature", r
	}

	pathPrivateKey := os.Getenv("SERVER_PRIVATE_KEY_PATH")

	privateKey, err := helper.LoadPrivateKey(pathPrivateKey)

	if err != nil {
		return false, "500", "Gagal load private key", r
	}

	accessTokenExp, ok := client["access_token_exp"].(int64)
	if !ok {
		return false, "500", "Masa berlaku access token tidak valid", r
	}

	expiredAt := time.Now().Add(time.Duration(accessTokenExp) * time.Second)

	access_token, err := helper.GenerateAccessToken(string(client["kid"].([]byte)), user.Id, privateKey, expiredAt)
	if err != nil {
		return false, "500", "Gagal membuat token", r
	}

	var refreshToken *string
	var refreshTokenExpiredAt *time.Time

	if client["is_refresh"].(int64) == 1 {
		refresh_token, refresh_token_hased, err := helper.GenerateRefreshToken()
		if err != nil {
			return false, "500", "Gagal membuat refresh token", r
		}

		refreshTokenExp, ok := client["refresh_token_exp"].(int64)
		if !ok {
			return false, "500", "Masa berlaku refresh token tidak valid", r
		}

		refreshExpiredAt := time.Now().Add(time.Duration(refreshTokenExp) * time.Second)

		dataRefreshToken := model.Api_refresh_token{
			Id_client:     client["id_client"].(int64),
			Id_client_key: client["id"].(int64),
			Id_user:       user.Id,
			Refresh_token: refresh_token_hased,
			Is_revoked:    0,
			Expired_date:  refreshExpiredAt,
			Create_user:   username,
			Create_date:   time.Now(),
		}

		_, statusInsertTrefreshToken, statusCode, message := s.AuthRepository.InsertRefreshToken(ctx, tx, dataRefreshToken)

		if !statusInsertTrefreshToken {
			return statusInsertTrefreshToken, statusCode, message, r
		}

		refreshTokenExpiredAt = &refreshExpiredAt
		refreshToken = &refresh_token
	}

	statusLastLogin, statusCodeLastLogin, messageLastLogin := s.AuthRepository.UpdateLastLogin(ctx, tx, username)

	if !statusLastLogin {
		return statusLastLogin, statusCodeLastLogin, messageLastLogin, r
	}

	if err := tx.Commit(); err != nil {
		return false, "500", "Gagal commit", r
	}

	data_response := dto.AuthResponse{
		Access_token:       access_token,
		Token_type:         "Bearer",
		Expires_in:         strconv.FormatInt(accessTokenExp, 10),
		Refresh_token:      refreshToken,
		Refresh_expired_at: refreshTokenExpiredAt,
	}

	return true, "200", "Berhasil", data_response
}
