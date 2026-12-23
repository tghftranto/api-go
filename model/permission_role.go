package model

import "time"

type Permission_role struct {
	id               int64
	id_permission    int64
	id_role          int64
	can_read         int
	can_create       int
	can_update       int
	can_delete       int
	is_active        int
	create_user      string
	create_date      time.Time
	last_update_user string
	last_update_date time.Time
}
