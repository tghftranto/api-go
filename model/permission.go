package model

import "time"

type Permission struct {
	id               int64
	permission_code  string
	permission_name  string
	endpoint         string
	description      string
	is_active        int
	create_user      string
	create_date      time.Time
	last_update_user string
	last_update_date time.Time
}
