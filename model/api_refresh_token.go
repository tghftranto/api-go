package model

import "time"

type Api_refresh_token struct {
	Id             int64
	Id_client      int64
	Id_client_key  int64
	Id_user        int64
	Refresh_token  string
	Is_revoked     int
	Expired_date   time.Time
	Revoked_date   time.Time
	Revoked_reason string
	Create_date    time.Time
	Create_user    string
}
