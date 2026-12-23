package helper

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
)

func VerifySignatureAuth(publicKeyPath, stringToSign, signatureBase64 string) (status bool, message string) {

	publicKeyFile, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return false, "gagal membaca public key"
	}

	block, _ := pem.Decode(publicKeyFile)
	if block == nil {
		return false, "format public key tidak valid"
	}

	parsedKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return false, "gagal parsing public key"
	}

	publicKey, ok := parsedKey.(*rsa.PublicKey)
	if !ok {
		return false, "public key bukan RSA"
	}

	signature, err := base64.StdEncoding.DecodeString(signatureBase64)
	if err != nil {
		return false, "format signature tidak valid"
	}

	hash := sha256.Sum256([]byte(stringToSign))

	err = rsa.VerifyPKCS1v15(
		publicKey,
		crypto.SHA256,
		hash[:],
		signature,
	)

	if err != nil {
		return false, "signature tidak valid"
	}

	return true, ""
}
