package model

import "time"

type Client_ip_whitelist struct {
	Id               int64
	Id_client        int64
	Ip_whitelist     string
	Is_active        int
	Create_user      string
	Create_date      time.Time
	Last_update_user string
	Last_update_date time.Time
}
