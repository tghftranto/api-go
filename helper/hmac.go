package helper

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
)

func GenerateHMACSHA512(clientSecret, stringToSign string) string {
	mac := hmac.New(sha512.New, []byte(clientSecret))
	mac.Write([]byte(stringToSign))

	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func VerifyHMACSHA512(clientSecret, stringToSign, signature string) bool {
	expected := GenerateHMACSHA512(clientSecret, stringToSign)

	return hmac.Equal(
		[]byte(expected),
		[]byte(signature),
	)
}

func SHA256Hex(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}
