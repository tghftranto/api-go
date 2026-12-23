package model

import (
	"database/sql"
	"encoding/json"
	"time"
)

type Api_logs struct {
	Id               int64
	Id_client        sql.NullInt64
	Id_client_key    sql.NullInt64
	Id_user          sql.NullInt64
	Http_method      string
	Endpoint         string
	Ip               string
	Forwarded_for    string
	User_agent       string
	Origin           string
	Referer          string
	Request_headers  json.RawMessage
	Request_body     json.RawMessage
	Response_headers json.RawMessage
	Response_body    json.RawMessage
	Status_code      int
	Duration         int
	Created_date     time.Time
}
