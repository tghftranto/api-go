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

type AuthController struct {
	AuthService interfaces.IAuthService
}

func NewAuthController(AuthService interfaces.IAuthService) interfaces.IAuthController {
	return &AuthController{
		AuthService: AuthService,
	}
}

func (a *AuthController) Auth(w http.ResponseWriter, r *http.Request, p httprouter.Params) {

	var request dto.AuthRequest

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

	request.Kid = r.Header.Get("X-CLIENT-KEY")
	request.Timestamp = r.Header.Get("X-TIMESTAMP")
	request.Signature = r.Header.Get("X-SIGNATURE")

	status, statusCode, message, data := a.AuthService.Auth(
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
