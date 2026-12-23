package helper

import (
	"context"
)

// Key untuk menyimpan data logging di context.
type logContextKey struct{}

// Struktur data identitas request.
type RequestLogContext struct {
	IDClient    int64
	IDClientKey int64
	IDUser      int64
	Kid         string
	SecretKey   string
}

// Membuat context logging baru.
func NewLogContext(ctx context.Context) context.Context {

	logData := &RequestLogContext{}

	return context.WithValue(
		ctx,
		logContextKey{},
		logData,
	)
}

// Mengambil pointer data logging dari context.
func getLogContext(ctx context.Context) *RequestLogContext {

	logData, ok := ctx.Value(logContextKey{}).(*RequestLogContext)

	if !ok || logData == nil {
		return nil
	}

	return logData
}

// Menyimpan identitas client dan client key.
func SetClientLogContext(
	ctx context.Context,
	clientID int64,
	clientKeyID int64,
	Kid string,
	SecretKey string,
) bool {

	logData := getLogContext(ctx)

	if logData == nil {
		return false
	}

	logData.IDClient = clientID
	logData.IDClientKey = clientKeyID
	logData.Kid = Kid
	logData.SecretKey = SecretKey

	return true
}

// Menyimpan identitas user.
func SetUserLogContext(
	ctx context.Context,
	userID int64,
) bool {

	logData := getLogContext(ctx)

	if logData == nil {
		return false
	}

	logData.IDUser = userID

	return true
}

// Mengambil seluruh identitas logging.
func GetLogContext(
	ctx context.Context,
) (RequestLogContext, bool) {

	logData := getLogContext(ctx)

	if logData == nil {
		return RequestLogContext{}, false
	}

	return *logData, true
}
