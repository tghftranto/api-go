package model

import "time"

type Client_key struct {
	Id                    int64
	Id_client             int64
	Kid                   string
	Channel_id            string
	Key_file              string
	Is_auto_refresh_token int
	Is_refresh            int
	Is_active             int
	Create_user           string
	Create_date           time.Time
	Last_update_user      string
	Last_update_date      time.Time
}
