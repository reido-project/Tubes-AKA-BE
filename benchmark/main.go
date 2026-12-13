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

	sizes := []int{100, 1000, 5000, 10000, 50000, 100000}
	var sumCop float64
	var count int

	for _, sz := range sizes {
		cop := benchmarkLinearSearchCop(data, sz)
		if cop > 0 {
			sumCop += cop
			count++
		}
	}

	if count > 0 {
		avgCop := sumCop / float64(count)
		fmt.Printf("Rata-rata Cop linear search: %.4f ns\n", avgCop)
	}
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

var sinkLinear int

func benchmarkLinearSearchCop(data []transaction, n int) float64 {
	if len(data) == 0 || n <= 0 {
		fmt.Println("Data kosong atau n tidak valid")
		return 0
	}
	if n > len(data) {
		n = len(data)
	}

	// Pakai nilai yang diasumsikan tidak ada di slice (worst-case scan sampai akhir)
	targetID := data[0].ID - 1
	// Pastikan targetID benar-benar tidak ada di data[:n]
	for i := range n {
		if data[i].ID == targetID {
			targetID--
			i = -1
		}
	}

	// Jumlah pengulangan disesuaikan supaya durasi total cukup stabil diukur
	repetitions := 100
	if n <= 1000 {
		repetitions = 2000
	} else if n <= 10000 {
		repetitions = 500
	}

	foundIdx := -1
	start := time.Now()
	for range repetitions {
		idx := -1
		for i := range n {
			if data[i].ID == targetID {
				idx = i
				break
			}
		}
		foundIdx = idx
	}
	elapsed := time.Since(start)
	sinkLinear = foundIdx

	totalSteps := float64(n) * float64(repetitions)
	copNs := float64(elapsed.Nanoseconds()) / totalSteps

	fmt.Printf("n=%d, reps=%d, total langkah=%.0f, total waktu=%v, estimasi Cop=%.4f ns\n",
		n, repetitions, totalSteps, elapsed, copNs)

	return copNs
}
