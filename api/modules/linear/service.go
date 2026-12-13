package linear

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

	iterasi := 100000
	var resultIndex int

	start := time.Now()
	for i := 0; i < iterasi; i++ {
		resultIndex = linearSearch(data, id)
	}
	runningTime := time.Since(start)

	avgNs := float64(runningTime.Nanoseconds()) / float64(iterasi)
	avgMicro := math.Round((avgNs/1000.0)*1000) / 1000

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

func linearSearch(data []transaction, id uint64) int {
	for i := 0; i < len(data); i++ {
		if data[i].ID == id {
			return i
		}
	}

	return -1
}
