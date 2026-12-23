package helper

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func LoadPrivateKey(privateKeyPath string) (*rsa.PrivateKey, error) {

	// Membaca file private key
	keyData, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, err
	}

	// Decode PEM
	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, errors.New("private key PEM tidak valid")
	}

	// Parse PKCS8
	parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	// Pastikan RSA Private Key
	privateKey, ok := parsedKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key bukan RSA")
	}

	return privateKey, nil
}

func GenerateAccessToken(
	kid string,
	id_user int64,
	privateKey *rsa.PrivateKey,
	expiredAt time.Time,
) (string, error) {

	claims := jwt.MapClaims{
		"kid":      kid,
		"identity": id_user,
		"iat":      time.Now().Unix(),
		"exp":      expiredAt.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	return token.SignedString(privateKey)
}

func DecodeAccessToken(tokenString string, publicKey *rsa.PublicKey, allowExpired bool) (result jwt.MapClaims, status bool, message string) {

	parser := jwt.NewParser()

	if allowExpired {
		parser = jwt.NewParser(
			jwt.WithoutClaimsValidation(),
		)
	}

	token, err := parser.Parse(
		tokenString,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodRS256 {
				return nil, errors.New("algoritma JWT tidak valid")
			}

			return publicKey, nil
		},
	)

	if err != nil {
		return nil, false, err.Error()
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, false, "JWT tidak valid"
	}

	if allowExpired {
		// Validasi exp wajib tersedia dan bertipe numeric
		exp, ok := claims["exp"].(float64)
		if !ok {
			return nil, false, "Claim exp tidak valid"
		}

		// Validasi iat
		iat, ok := claims["iat"].(float64)
		if !ok {
			return nil, false, "Claim iat tidak valid"
		}

		if time.Unix(int64(iat), 0).After(time.Now()) {
			return nil, false, "Claim iat tidak valid"
		}

		// exp boleh lewat, tetapi tetap harus tersedia dan valid.
		_ = exp
	}

	return claims, true, ""
}

func LoadPublicKey(publicKeyPath string) (*rsa.PublicKey, error) {

	// Membaca file public key
	keyData, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, err
	}

	// Decode PEM
	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, errors.New("public key PEM tidak valid")
	}

	// Parse PKIX
	parsedKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	// Pastikan RSA Public Key
	publicKey, ok := parsedKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("public key bukan RSA")
	}

	return publicKey, nil
}
