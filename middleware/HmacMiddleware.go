package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"api-go/config"
	"api-go/helper"
	"api-go/interfaces"

	"github.com/julienschmidt/httprouter"
)

func HMACMiddleware(next httprouter.Handle, allowExpired bool, user interfaces.IUserRepository) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {

		// 1. Ambil ClientSecret dari context
		logData, ok := helper.GetLogContext(r.Context())
		if !ok || logData.SecretKey == "" {
			helper.ResponseWithoutData(
				w,
				401,
				"Client identity tidak valid",
				nil,
			)
			return
		}

		// 2. Ambil Authorization
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			helper.ResponseWithoutData(
				w,
				401,
				"Authorization tidak valid",
				nil,
			)
			return
		}

		accessToken := strings.TrimSpace(
			strings.TrimPrefix(authHeader, "Bearer "),
		)

		if accessToken == "" {
			helper.ResponseWithoutData(
				w,
				401,
				"Access token tidak ditemukan",
				nil,
			)
			return
		}

		if err := config.LoadEnv(); err != nil {
			helper.ResponseWithoutData(
				w,
				500,
				"Terjadi kesalahan (env)",
				nil,
			)
			return
		}

		pathPublicKey := os.Getenv("SERVER_PUBLIC_KEY_PATH")

		publicKey, err := helper.LoadPublicKey(pathPublicKey)

		if err != nil {
			helper.ResponseWithoutData(
				w,
				500,
				"Terjadi kesalahan (env load)",
				nil,
			)
			return
		}

		jwtMap, status, message := helper.DecodeAccessToken(accessToken, publicKey, allowExpired)

		if !status {
			helper.ResponseWithoutData(
				w,
				401,
				message,
				nil,
			)
			return
		}

		identity, ok := jwtMap["identity"].(float64)
		if !ok || identity <= 0 || identity != float64(int64(identity)) {
			helper.ResponseWithoutData(
				w,
				401,
				"Identitas tidak valid",
				nil,
			)
			return
		}

		user_id := int64(identity)

		tx, err := config.DB.BeginTx(r.Context(), nil)

		if err != nil {
			helper.ResponseWithoutData(
				w,
				500,
				"Terjadi kesalahan",
				nil,
			)
			return
		}

		defer tx.Rollback()

		user, status, statusCode, message := user.GetUserById(r.Context(), tx, user_id)

		httpStatus, err := strconv.Atoi(statusCode)

		if err != nil {
			httpStatus = 500
		}

		if !status {
			helper.ResponseWithoutData(
				w,
				httpStatus,
				message,
				nil,
			)
			return
		}

		if user.Id_client != logData.IDClient {
			helper.ResponseWithoutData(
				w,
				401,
				"Identitas tidak valid",
				nil,
			)
			return
		}

		kid := jwtMap["kid"].(string)

		if kid != logData.Kid {
			helper.ResponseWithoutData(
				w,
				401,
				"Identitas tidak valid",
				nil,
			)
			return
		}

		if !helper.SetUserLogContext(r.Context(), user_id) {
			helper.ResponseWithoutData(
				w,
				500,
				"Request log context tidak ditemukan",
				nil,
			)
			return
		}
		// 3. Ambil timestamp dan signature
		timestamp := r.Header.Get("X-TIMESTAMP")
		signature := r.Header.Get("X-SIGNATURE")

		if timestamp == "" || signature == "" {
			helper.ResponseWithoutData(
				w,
				401,
				"Signature atau timestamp tidak ditemukan",
				nil,
			)
			return
		}

		// 4. Baca request body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			helper.ResponseWithoutData(
				w,
				400,
				"Request body tidak valid",
				nil,
			)
			return
		}

		// Kembalikan body agar controller tetap bisa membacanya
		r.Body = io.NopCloser(bytes.NewBuffer(body))

		// 5. Minify JSON
		var minifiedBody bytes.Buffer

		if len(body) > 0 {
			if err := json.Compact(&minifiedBody, body); err != nil {
				helper.ResponseWithoutData(
					w,
					400,
					"Format JSON tidak valid",
					nil,
				)
				return
			}
		}

		// 6. Hash request body
		bodyHash := helper.SHA256Hex(minifiedBody.Bytes())

		// 7. Bentuk StringToSign
		stringToSign := strings.Join([]string{
			r.Method,
			r.URL.Path,
			accessToken,
			bodyHash,
			timestamp,
		}, ":")

		// 8. Verifikasi HMAC
		if !helper.VerifyHMACSHA512(
			logData.SecretKey,
			stringToSign,
			signature,
		) {
			helper.ResponseWithoutData(
				w,
				401,
				"Signature tidak valid",
				nil,
			)
			return
		}

		// 9. Lanjutkan ke middleware/controller berikutnya
		next(w, r, p)
	}
}
