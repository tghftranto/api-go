package interfaces

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type IAuthController interface {
	Auth(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
}
