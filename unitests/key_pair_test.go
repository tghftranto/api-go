package unitests

import (
	"api-go/config"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestPairKey(t *testing.T) {
	// Sesuaikan path kedua file ini.

	if err := config.LoadEnv(); err != nil {
		panic(err)
	}

	pathPublicKey := os.Getenv("CLIENT_PUBLIC_KEY_PATH")

	publicKeyPath := filepath.Join("../", pathPublicKey, "x_public_key.pem")

	privateKeyFile := os.Getenv("SERVER_PRIVATE_KEY_PATH")

	privateKeyPath := filepath.Join("../", privateKeyFile)
	// Baca private key
	privateData, err := os.ReadFile(privateKeyPath)
	if err != nil {
		panic(err)
	}

	privateBlock, _ := pem.Decode(privateData)
	if privateBlock == nil {
		panic("Private key PEM tidak valid")
	}

	var privateKey *rsa.PrivateKey

	if privateBlock.Type == "RSA PRIVATE KEY" {
		privateKey, err = x509.ParsePKCS1PrivateKey(privateBlock.Bytes)
	} else {
		key, parseErr := x509.ParsePKCS8PrivateKey(privateBlock.Bytes)
		if parseErr != nil {
			panic(parseErr)
		}

		var ok bool
		privateKey, ok = key.(*rsa.PrivateKey)
		if !ok {
			panic("Private key bukan RSA")
		}
	}

	if err != nil {
		panic(err)
	}

	// Baca public key
	publicData, err := os.ReadFile(publicKeyPath)
	if err != nil {
		panic(err)
	}

	publicBlock, _ := pem.Decode(publicData)
	if publicBlock == nil {
		panic("Public key PEM tidak valid")
	}

	publicKey, err := x509.ParsePKIXPublicKey(publicBlock.Bytes)
	if err != nil {
		panic(err)
	}

	rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		panic("Public key bukan RSA")
	}

	// Data pengujian
	message := []byte("TEST-KEY-PAIR")

	// Sign dengan private key
	hash := sha256.Sum256(message)

	signature, err := rsa.SignPKCS1v15(
		rand.Reader,
		privateKey,
		crypto.SHA256,
		hash[:],
	)
	if err != nil {
		panic(err)
	}

	// Verify dengan public key
	err = rsa.VerifyPKCS1v15(
		rsaPublicKey,
		crypto.SHA256,
		hash[:],
		signature,
	)

	if err != nil {
		fmt.Println("PRIVATE KEY DAN PUBLIC KEY TIDAK COCOK")
		return
	}

	fmt.Println("PRIVATE KEY DAN PUBLIC KEY COCOK")
}
