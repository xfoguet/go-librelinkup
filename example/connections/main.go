package main

import (
	"fmt"
	"log"
	"os"

	go_librelinkup "github.com/xfoguet/go-librelinkup"
)

func main() {
	token := os.Getenv("LLU_TOKEN")
	if token == "" {
		log.Fatalf("%s not set")
	}

	e := os.Getenv("LLU_EMAIL")
	p := os.Getenv("LLU_PASSWORD")

	c := go_librelinkup.NewClient(e, p)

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
