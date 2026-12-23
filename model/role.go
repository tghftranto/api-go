package model

import "time"

type Role struct {
	Id               int64
	Id_client        int64
	Role_code        string
	Role_name        string
	Is_active        int
	Create_user      string
	Create_date      time.Time
	Last_update_user string
	Last_update_date time.Time
}
