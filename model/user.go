package model

import "time"

type User struct {
	Id               int64
	Username         string
	Password         string
	Id_client        int64
	Last_login_date  time.Time
	Expired_at       time.Time
	Login_attemp     int
	Is_locked        int
	Is_active        int
	Create_user      string
	Create_date      time.Time
	Last_update_user string
	Last_update_date time.Time
}
