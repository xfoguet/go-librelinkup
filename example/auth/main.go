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
	fmt.Printf("client created")
	fmt.Printf("token: %s", c.GetToken())

	fmt.Println("success")
}
