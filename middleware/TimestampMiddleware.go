package middleware

import (
	"api-go/helper"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
)

func TimestampMiddleware(next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		timestamp := r.Header.Get("X-TIMESTAMP")

		if timestamp == "" {
			helper.ResponseWithoutData(
				w,
				400,
				"X-TIMESTAMP tidak ditemukan",
				nil,
			)
			return
		}

		parsedTime, err := time.Parse(time.RFC3339, timestamp)

		if err != nil {
			helper.ResponseWithoutData(
				w,
				400,
				"X-TIMESTAMP tidak valid",
				nil,
			)
			return
		}

		if time.Since(parsedTime) > 5*time.Minute ||
			time.Until(parsedTime) > 5*time.Minute {

			helper.ResponseWithoutData(
				w,
				400,
				"X-TIMESTAMP tidak valid",
				nil,
			)
			return
		}
		next(w, r, p)
	}
}
