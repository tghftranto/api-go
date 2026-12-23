package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"

	"api-go/config"
	"api-go/helper"
	"api-go/interfaces"
)

func IPAuthMiddleware(repo interfaces.IIpWhitelistRepository) func(httprouter.Handle) httprouter.Handle {

	return func(next httprouter.Handle) httprouter.Handle {

		return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
			kid := r.Header.Get("X-CLIENT-KEY")

			if kid == "" {
				helper.ResponseWithoutData(
					w,
					401,
					"X-CLIENT-KEY tidak ditemukan",
					nil,
				)
				return
			}

			host, _, err := net.SplitHostPort(r.RemoteAddr)

			if err != nil {
				host = r.RemoteAddr
			}

			parsedIP := net.ParseIP(strings.TrimSpace(host))

			if parsedIP == nil {
				helper.ResponseWithoutData(
					w,
					401,
					"IP Address tidak valid",
					nil,
				)
				return
			}

			ipAddress := parsedIP.String()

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

			id_client, id_client_key, status, statusCode, message := repo.CheckAllowIP(r.Context(), tx, kid, ipAddress)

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

			if !helper.SetClientLogContext(r.Context(), id_client, id_client_key, kid, "") {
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
