package main

import (
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	sqlbuilder "gitlab.com/Norvet/nvtsb"
	"gitlab.com/Norvet/nvtsql"
)

var sinkOp int

func main() {
	if err := godotenv.Load("../.env"); err != nil {
		log.Fatalf("Fatal: .env file not found. Details: %v", err)
	}

	// Connect Database
	_, err := initNorvet()

	if err != nil {
		fmt.Println("Failed to init norvet: ", err)
		return
	}

	db, err := sqlbuilder.ConnectGoqu()

	if err != nil {
		log.Fatalf("Failed to initialize database: %v\n", err)
	}

	defer func() {
		if err := nvtsql.CloseAll(); err != nil {
			log.Printf("Error closing database: %v\n", err)
		}
	}()

	data, err := findAll(db)
	benchmarkBasicOp(data)
}

func benchmarkBasicOp(data []transaction) {
	if len(data) <= 1000 {
		fmt.Println("Jumlah data kurang dari 1001")
		return
	}

	targetID := data[1000].ID
	iterasi := 1000000
	dummy := 0

	start := time.Now()
	for range iterasi {
		if data[1000].ID == targetID {
			dummy++
		}
	}
	elapsed := time.Since(start)
	sinkOp = dummy

	tOp := float64(elapsed.Nanoseconds()) / float64(iterasi)
	fmt.Printf("Durasi 1 operasi dasar: %.4f ns\n", tOp)
}
