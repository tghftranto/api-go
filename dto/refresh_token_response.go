package dto

import "time"

type RefreshTokenResponse struct {
	Access_token       string
	Token_type         string
	Expires_in         string
	Refresh_token      string
	Refresh_expired_at time.Time
}
