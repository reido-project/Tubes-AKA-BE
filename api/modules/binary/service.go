package binary

import (
	"math"
	"time"
)

type service struct {
	repo *repository
}

func newService(repo *repository) *service {
	return &service{repo: repo}
}

func (s *service) search(id uint64) (*response, error) {
	data, err := s.repo.findAll()

	if err != nil {
		return nil, err
	}

	var resultIndex int
	var total time.Duration

	for range sampleCount {
		evictCache()

		start := time.Now()
		searchSink = binarySearch(data, id, 0, len(data)-1)
		total += time.Since(start)
	}
	resultIndex = searchSink

	avgNs := float64(total.Nanoseconds()) / sampleCount
	avgMicro := math.Round(avgNs) / 1000

	response := &response{
		Total:       0.0,
		RunningTime: avgMicro,
	}

	if resultIndex >= 0 && resultIndex < len(data) {
		result := data[resultIndex]

		response.Total = math.Ceil(float64(result.Price)*float64(result.Quantity)*100) / 100

		t, err := time.Parse(time.RFC3339, result.Date)

		if err != nil {
			return nil, err
		}

		date := t.Format("1 January 2006")
		result.Date = date

		response.Data = result
	}

	return response, nil
}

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
