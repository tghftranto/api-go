package controller

import (
	"api-go/helper"
	"api-go/interfaces"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type MasterProvinceController struct {
	MasterProvinceService interfaces.IMasterProvinceService
}

func NewMasterProvinceController(MasterProvinceService interfaces.IMasterProvinceService) interfaces.IMasterProvinceController {
	return &MasterProvinceController{
		MasterProvinceService: MasterProvinceService,
	}
}

func (a *MasterProvinceController) GetAll(w http.ResponseWriter, r *http.Request, p httprouter.Params) {

	status, statusCode, message, data := a.MasterProvinceService.GetAll(
		r.Context(),
	)

	httpStatus, err := strconv.Atoi(statusCode)

	if err != nil || httpStatus < 100 || httpStatus > 599 {
		httpStatus = http.StatusInternalServerError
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

	helper.ResponseWithData(
		w,
		httpStatus,
		message,
		data,
	)
}
