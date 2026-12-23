package unitests

import (
	"api-go/config"
	"api-go/repository"
	"context"
	"testing"
)

func TestGetUserByUsername(t *testing.T) {
	_, err := config.DbPorto()
	if err != nil {
		t.Fatal(err)
	}
	defer config.DB.Close()

	tx, err := config.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	repo := repository.NewAuthRepository()

	data, status, _, message := repo.GetUserByUsername(
		context.Background(),
		tx,
		"administrator",
	)

	t.Log("Data:", data)
	t.Log("Status:", status)
	t.Log("Message:", message)

	if !status {
		t.Errorf("Repository gagal: %s", message)
	}
}

func TestGetClientKey(t *testing.T) {
	_, err := config.DbPorto()
	if err != nil {
		t.Fatal(err)
	}
	defer config.DB.Close()

	tx, err := config.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	repo := repository.NewAuthRepository()

	data, status, _, message := repo.GetClientKey(
		context.Background(),
		tx,
		"KEY-ADM000",
	)

	t.Log("Data:", data)
	t.Log("Status:", status)
	t.Log("Message:", message)

	if !status {
		t.Errorf("Repository gagal: %s", message)
	}
}
