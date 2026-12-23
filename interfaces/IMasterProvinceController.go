package interfaces

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type IMasterProvinceController interface {
	GetAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
}
