package model

import "time"

type Client struct {
	Id                int64
	Client_code       string
	Client_name       string
	Id_level          int64
	Client_type       string
	Npwp              string
	Ktp               string
	Client_secret     string
	Access_token_exp  int
	Refresh_token_exp int
	Logo              string
	Is_active         int
	Create_user       string
	Create_date       time.Time
	Last_update_user  string
	Last_update_date  time.Time
}
