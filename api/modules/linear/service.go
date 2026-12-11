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

	start := time.Now()
	resultIndex := linearSearch(data, id)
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

func linearSearch(data []transaction, id uint64) int {
	for i := 0; i < len(data); i++ {
		if data[i].ID == id {
			return i
		}
	}

	return -1
}