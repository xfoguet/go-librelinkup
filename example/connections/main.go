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
		fmt.Printf("Patient: %s %s id:%s\n", conn.FirstName, conn.LastName, conn.PatientID)
	}

	patientId := co.Data[0].PatientID

	// get graph data
	graph, err := c.GetCgmData(patientId)
	if err != nil {
		log.Fatal(err)
		return
	}

	for _, point := range graph.Data.GraphData {
		fmt.Printf("Time: %s, Value: %d\n", point.Timestamp, point.ValueInMgPerDl)
	}

}
