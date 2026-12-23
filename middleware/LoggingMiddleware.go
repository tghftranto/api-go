package middleware

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"

	"api-go/helper"
	"api-go/interfaces"
	"api-go/model"
)

// ResponseRecorder digunakan untuk menangkap response dari handler.
type ResponseRecorder struct {
	http.ResponseWriter
	StatusCode int
	Body       bytes.Buffer
}

func NewResponseRecorder(w http.ResponseWriter) *ResponseRecorder {
	return &ResponseRecorder{
		ResponseWriter: w,
		StatusCode:     http.StatusOK,
	}
}

func (rec *ResponseRecorder) WriteHeader(statusCode int) {
	// Hindari WriteHeader dipanggil berkali-kali.
	if rec.StatusCode != http.StatusOK {
		return
	}

	rec.StatusCode = statusCode
	rec.ResponseWriter.WriteHeader(statusCode)
}

func (rec *ResponseRecorder) Write(data []byte) (int, error) {
	rec.Body.Write(data)
	return rec.ResponseWriter.Write(data)
}

// LoggingMiddleware
func LoggingMiddleware(
	db *sql.DB,
	repo interfaces.IApiLogsRepository,
) func(httprouter.Handle) httprouter.Handle {

	return func(next httprouter.Handle) httprouter.Handle {

		return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {

			startTime := time.Now()

			// 1. Buat Log Context.
			ctx := helper.NewLogContext(r.Context())
			r = r.WithContext(ctx)

			// 2. Ambil informasi request.
			requestBody, err := io.ReadAll(r.Body)
			if err != nil {
				log.Printf("Gagal membaca request body: %v", err)
			}

			// Kembalikan body agar tetap bisa dibaca controller.
			r.Body = io.NopCloser(bytes.NewBuffer(requestBody))

			// Mask password dan refresh_token.
			maskedRequestBody := maskJSONBody(requestBody)

			requestHeaders, _ := json.Marshal(r.Header)

			// 3. Ambil informasi IP.
			ipAddress := r.RemoteAddr
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err == nil {
				ipAddress = host
			}

			// 4. Siapkan response recorder.
			recorder := NewResponseRecorder(w)

			// 5. Jalankan middleware/controller berikutnya.
			next(recorder, r, p)

			// 6. Ambil response setelah handler selesai.
			duration := time.Since(startTime).Milliseconds()

			maskedResponseBody := maskJSONBody(recorder.Body.Bytes())

			responseHeaders, _ := json.Marshal(recorder.Header())

			// 7. Ambil ID dari Log Context.
			logData, ok := helper.GetLogContext(r.Context())

			var idClient, idClientKey, idUser sql.NullInt64

			if ok {
				idClient = sql.NullInt64{
					Int64: logData.IDClient,
					Valid: logData.IDClient != 0,
				}

				idClientKey = sql.NullInt64{
					Int64: logData.IDClientKey,
					Valid: logData.IDClientKey != 0,
				}

				idUser = sql.NullInt64{
					Int64: logData.IDUser,
					Valid: logData.IDUser != 0,
				}
			} else {
				log.Printf("Log Context tidak ditemukan")
			}

			// 8. Siapkan data API Logs.
			dataLog := model.Api_logs{
				Id_client:     idClient,
				Id_client_key: idClientKey,
				Id_user:       idUser,

				Http_method: r.Method,
				Endpoint:    r.URL.Path,
				Ip:          ipAddress,

				Forwarded_for: r.Header.Get("X-Forwarded-For"),
				User_agent:    r.UserAgent(),
				Origin:        r.Header.Get("Origin"),
				Referer:       r.Referer(),

				Request_headers:  json.RawMessage(requestHeaders),
				Request_body:     json.RawMessage(maskedRequestBody),
				Response_headers: json.RawMessage(responseHeaders),
				Response_body:    json.RawMessage(maskedResponseBody),

				Status_code:  recorder.StatusCode,
				Duration:     int(duration),
				Created_date: time.Now(),
			}

			// 9. Simpan log dengan transaksi terpisah.
			logCtx := context.Background()

			tx, err := db.BeginTx(logCtx, nil)
			if err != nil {
				log.Printf("Gagal memulai transaksi API Logs: %v", err)
				return
			}
			defer tx.Rollback()

			_, status, statusCode, message := repo.Insert(
				logCtx,
				tx,
				dataLog,
			)

			if !status {
				log.Printf(
					"Gagal menyimpan API Logs. Status: %s, Message: %s",
					statusCode,
					message,
				)
				return
			}

			if err := tx.Commit(); err != nil {
				log.Printf("Gagal commit API Logs: %v", err)
				return
			}
		}
	}
}

// Mask password dan refresh_token pada JSON secara rekursif.
func maskJSONBody(body []byte) []byte {

	if len(bytes.TrimSpace(body)) == 0 {
		return []byte("null")
	}

	var data interface{}

	if err := json.Unmarshal(body, &data); err != nil {
		return []byte("null")
	}

	maskJSONValue(data)

	result, err := json.Marshal(data)
	if err != nil {
		return []byte("null")
	}

	return result
}

func maskJSONValue(data interface{}) {

	switch value := data.(type) {

	case map[string]interface{}:

		for key, item := range value {

			lowerKey := strings.ToLower(key)

			if lowerKey == "password" || lowerKey == "refresh_token" {
				value[key] = "[REDACTED]"
				continue
			}

			maskJSONValue(item)
		}

	case []interface{}:

		for _, item := range value {
			maskJSONValue(item)
		}
	}
}
