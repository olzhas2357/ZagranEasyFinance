package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Dominic-Talgatto/go-project/internal/db"
	"github.com/Dominic-Talgatto/go-project/internal/user"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if len(os.Args) != 5 {
		log.Fatalf("usage: go run ./cmd/create-user <email> <password> <first_name> <last_name>")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(os.Args[2]), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	email := os.Args[1]
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	pool := db.NewPool(databaseURL)
	defer pool.Close()
	if err := db.EnsureAccessControlSchema(context.Background(), pool); err != nil {
		log.Fatal(err)
	}
	repository := user.NewRepository(pool)
	account := &user.User{
		FirstName:    os.Args[3],
		LastName:     os.Args[4],
		Email:        &email,
		PasswordHash: string(passwordHash),
	}
	if err := repository.CreateUser(context.Background(), account); err != nil {
		log.Fatal(err)
	}
	if err := db.EnsureAccessControlSchema(context.Background(), pool); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("user created: %s\n", email)
}
