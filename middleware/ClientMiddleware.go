package middleware

import (
	"api-go/config"
	"api-go/helper"
	"api-go/interfaces"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

func ClientMiddleware(client interfaces.IClientRepository, client_key interfaces.IClientKeyRepository) func(httprouter.Handle) httprouter.Handle {
	return func(next httprouter.Handle) httprouter.Handle {
		return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
			partner_id := r.Header.Get("X-PARTNER-ID")
			channel_id := r.Header.Get("CHANNEL-ID")

			if partner_id == "" {
				helper.ResponseWithoutData(
					w,
					401,
					"X-PARTNER-ID tidak ditemukan",
					nil,
				)
				return
			}

			if channel_id == "" {
				helper.ResponseWithoutData(
					w,
					401,
					"CHANNEL-ID tidak ditemukan",
					nil,
				)
				return
			}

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

			client, status, statusCode, message := client.GetClientByCode(r.Context(), tx, partner_id)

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
			if client.Is_active != 1 {
				helper.ResponseWithoutData(
					w,
					403,
					"Partner sudah tidak di izinkan",
					nil,
				)
				return
			}

			client_key, status, statusCode, message := client_key.GetClientKeyByChannel(r.Context(), tx, channel_id)

			httpStatus_key, err := strconv.Atoi(statusCode)

			if err != nil {
				httpStatus_key = 500
			}

			if !status {
				helper.ResponseWithoutData(
					w,
					httpStatus_key,
					message,
					nil,
				)
				return
			}

			if client_key.Is_active != 1 {
				helper.ResponseWithoutData(
					w,
					403,
					"Channel sudah tidak di izinkan",
					nil,
				)
				return
			}

			if client_key.Id_client != client.Id {
				helper.ResponseWithoutData(
					w,
					429,
					"Conflict",
					nil,
				)
				return
			}

			if !helper.SetClientLogContext(r.Context(), client.Id, client_key.Id, client_key.Kid, client.Client_secret) {
				helper.ResponseWithoutData(
					w,
					500,
					"Request log context tidak ditemukan",
					nil,
				)
				return
			}

			next(w, r, p)
		}
	}
}
