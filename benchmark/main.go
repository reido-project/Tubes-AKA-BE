package main

import (
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	sqlbuilder "gitlab.com/Norvet/nvtsb"
	"gitlab.com/Norvet/nvtsql"
)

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

	if err != nil {
		log.Printf("Failed to fetch data: %v\n", err)
		return
	}

	/* // BINARY SEARCH
	if len(data) > 0 {
		warmUpBenchmark(data, data[len(data)-1].ID, 300)
	}

	for _, sz := range []int{100, 1000, 5000, 10000, 50000, 100000} {
		if sz > len(data) {
			break
		}
		sub := data[:sz]
		cop, k, overhead, t := benchmarkBasicOp(sub, sub[sz-1].ID) // elemen terakhir = worst case
		fmt.Printf("n=%d C(n)=%d Cop=%.4f ns overhead=%.1f ns T=%.1f ns\n", sz, k, cop, overhead, t)
	}

	*/

	// LINEAR SEARCH
	if len(data) > 0 {
		warmUpLinear(data, data[len(data)-1].ID, 300)
	}

	for _, sz := range []int{100, 1000, 5000, 10000, 50000, 100000} {
		if sz > len(data) {
			break
		}
		sub := data[:sz]
		cop, k, overhead, t := benchmarkLinearSearchCop(sub, sub[sz-1].ID) // elemen terakhir = worst case
		fmt.Printf("n=%d C(n)=%d Cop=%.4f ns overhead=%.1f ns T=%.1f ns\n", sz, k, cop, overhead, t)
	}
}

func warmUpBenchmark(data []transaction, targetID uint64, iterations int) {
	for range iterations {
		evictCache()
		searchSink = binarySearch(data, targetID, 0, len(data)-1)
	}
}

// ===== Harus sama persis dengan service.go =====

var searchSink int

const sampleCount = 101

var evictBuf = make([]byte, 64<<20) // 64 MiB, L3 lu 16 MiB

func evictCache() {
	for i := 0; i < len(evictBuf); i += 64 { // 1 byte per cache line
		evictBuf[i]++
	}
}

func binarySearch(data []transaction, id uint64, bawah int, atas int) int {
	if bawah > atas {
		return -1
	}

	mid := (atas + bawah) / 2

	if data[mid].ID < id {
		return binarySearch(data, id, mid+1, atas)
	} else if data[mid].ID > id {
		return binarySearch(data, id, bawah, mid-1)
	}

	return mid
}

// ===============================================

// jalurBinarySearch mencatat index mid yang dikunjungi saat mencari id
func jalurBinarySearch(data []transaction, id uint64) []int {
	var jalur []int
	bawah, atas := 0, len(data)-1

	for bawah <= atas {
		mid := (atas + bawah) / 2
		jalur = append(jalur, mid)

		if data[mid].ID < id {
			bawah = mid + 1
		} else if data[mid].ID > id {
			atas = mid - 1
		} else {
			break
		}
	}
	return jalur
}

// benchmarkBasicOp mengukur dengan cara yang sama seperti search().
// Return: Cop (ns), C(n), overhead timer (ns), dan T terukur (ns).
func benchmarkBasicOp(data []transaction, targetID uint64) (cop float64, k int, overhead float64, t float64) {
	k = len(jalurBinarySearch(data, targetID))
	if k == 0 {
		return
	}

	var total, kosong time.Duration

	for range sampleCount {
		evictCache() // di luar timer

		start := time.Now()
		searchSink = binarySearch(data, targetID, 0, len(data)-1)
		total += time.Since(start)

		// timer kosong, buat tau biaya time.Now + time.Since
		evictCache()

		start = time.Now()
		kosong += time.Since(start)
	}

	t = float64(total.Nanoseconds()) / sampleCount
	overhead = float64(kosong.Nanoseconds()) / sampleCount
	cop = (t - overhead) / float64(k)
	return
}

// =============== LINEAR SEARCH ============== //

// Harus sama persis dengan linearService.go
func linearSearch(data []transaction, id uint64) int {
	for i := 0; i < len(data); i++ {
		if data[i].ID == id {
			return i
		}
	}

	return -1
}

func warmUpLinear(data []transaction, targetID uint64, iterations int) {
	for range iterations {
		evictCache()
		searchSink = linearSearch(data, targetID)
	}
}

// Return: Cop (ns), C(n), overhead timer (ns), dan T terukur (ns).
func benchmarkLinearSearchCop(data []transaction, targetID uint64) (cop float64, k int, overhead float64, t float64) {
	// C(n) = jumlah elemen yang dicek = index ketemu + 1
	idx := linearSearch(data, targetID)
	if idx >= 0 {
		k = idx + 1
	} else {
		k = len(data) // nggak ketemu = scan semua
	}
	if k == 0 {
		return
	}

	var total, kosong time.Duration

	for range sampleCount {
		evictCache() // di luar timer

		start := time.Now()
		searchSink = linearSearch(data, targetID)
		total += time.Since(start)

		// timer kosong, buat tau biaya time.Now + time.Since
		evictCache()

		start = time.Now()
		kosong += time.Since(start)
	}

	t = float64(total.Nanoseconds()) / sampleCount
	overhead = float64(kosong.Nanoseconds()) / sampleCount
	cop = (t - overhead) / float64(k)
	return
}
