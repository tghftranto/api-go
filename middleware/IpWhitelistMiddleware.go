package middleware

import (
	"database/sql"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"

	"api-go/config"
	"api-go/helper"
	"api-go/interfaces"
)

func IPMiddleware(repo interfaces.IIpWhitelistRepository) func(httprouter.Handle) httprouter.Handle {

	return func(next httprouter.Handle) httprouter.Handle {

		return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
			logData, ok := helper.GetLogContext(r.Context())

			var Kid sql.NullString

			if ok {
				Kid = sql.NullString{
					String: logData.Kid,
					Valid:  logData.Kid != "",
				}
			} else {
				helper.ResponseWithoutData(
					w,
					401,
					"IP Address tidak valid (context not found)",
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

			_, _, status, statusCode, message := repo.CheckAllowIP(r.Context(), tx, Kid.String, ipAddress)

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

			next(w, r, p)
		}
	}
}
