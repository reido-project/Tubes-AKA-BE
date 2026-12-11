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

	start := time.Now()
	resultIndex := binarySearch(data, id, 0, len(data)-1)
	runningTime := time.Since(start)

	runningTimeNs := float64(runningTime)
	runningTimeMicro := runningTimeNs / float64(time.Microsecond)

	response := &response{
		Total:       0.0,
		RunningTime: runningTimeMicro,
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

func binarySearch(data []transaction, id uint64, bawah int, atas int) int {
	mid := (atas + bawah) / 2

	if data[mid].ID > id {
		return binarySearch(data, id, bawah, mid-1)
	} else if data[mid].ID < id {
		return binarySearch(data, id, mid+1, atas)
	} else if data[mid].ID == id {
		return mid
	}

	return -1
}

