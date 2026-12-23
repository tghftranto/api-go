package model

import "time"

type Client_level struct {
	id               int64
	level_code       string
	level_name       string
	description      string
	is_active        int
	create_user      string
	create_date      time.Time
	last_update_user string
	last_update_date time.Time
}
