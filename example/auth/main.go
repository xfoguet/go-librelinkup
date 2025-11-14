package main

import (
	lluClient "github.com/xfoguet/go-librelinkup"
)

import (
	"fmt"
	"log"
	"os"
)

func main() {
	email := os.Getenv("LLU_EMAIL")
	password := os.Getenv("LLU_PASSWORD")

	fmt.Printf("creating new client for %s", email)
	c := lluClient.NewClient(email, password)
	err := c.Login()
	if err != nil {
		log.Fatal(err)
		return
	}

	co, err := c.GetConnections()
	if err != nil {
		log.Fatal(err)
		return
	}
	for _, conn := range co.Data {
		fmt.Printf("connection: %s", conn)
	}

	fmt.Println("success")
}
