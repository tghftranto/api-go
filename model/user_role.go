package model

import "time"

type User_role struct {
	Id               int64
	Id_user          int64
	Id_role          int64
	Is_active        int
	Create_user      string
	Create_date      time.Time
	Last_update_user string
	Last_update_date time.Time
}
