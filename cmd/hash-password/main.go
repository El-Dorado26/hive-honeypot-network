package main

import (
	"fmt"
	"os"

	"hive-honeypot-network/internal/auth"
)

func main() {
	hash, err := auth.HashPassword(os.Getenv("NEW_PASSWORD"))
	if err != nil {
		panic(err)
	}
	fmt.Println(hash)
}
