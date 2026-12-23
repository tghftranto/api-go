package controller

import (
	"api-go/dto"
	"api-go/helper"
	"api-go/interfaces"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type RefreshTokenController struct {
	RefreshTokenService interfaces.IRefreshTokenService
}

func NewRefreshTokenController(RefreshTokenService interfaces.IRefreshTokenService) interfaces.IRefreshTokenController {
	return &RefreshTokenController{
		RefreshTokenService: RefreshTokenService,
	}
}

func (a *RefreshTokenController) RefreshToken(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	var request dto.RefreshTokenRequest

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&request); err != nil {
		helper.ResponseWithoutData(
			w,
			400,
			"Format request tidak valid",
			nil,
		)
		return
	}

	status, statusCode, message, data := a.RefreshTokenService.RefreshToken(
		r.Context(),
		request,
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
