package interfaces

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type IRefreshTokenController interface {
	RefreshToken(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
}
