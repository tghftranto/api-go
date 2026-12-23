package middleware

import (
	"net/http"

	"github.com/julienschmidt/httprouter"

	"api-go/helper"
)

func AuthMiddleware(next httprouter.Handle) httprouter.Handle {

	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {

		kid := r.Header.Get("X-CLIENT-KEY")
		signature := r.Header.Get("X-SIGNATURE")

		if kid == "" {
			helper.ResponseWithoutData(
				w,
				400,
				"X-CLIENT-KEY tidak ditemukan",
				nil,
			)
			return
		}

		if signature == "" {
			helper.ResponseWithoutData(
				w,
				400,
				"X-SIGNATURE tidak ditemukan",
				nil,
			)
			return
		}
		next(w, r, p)
	}
}
