package dto

type AuthRequest struct {
	Username  string
	Password  string
	Signature string
	Timestamp string
	Kid       string
}
