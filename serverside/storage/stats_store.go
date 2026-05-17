package storage

import "logicquiz/serverside/models"

type StatsStore struct {
	attempts []models.TaskAttemptSubmission
}

func NewStatsStore() *StatsStore {
	return &StatsStore{
		attempts: []models.TaskAttemptSubmission{},
	}
}

func (s *StatsStore) Add(sub models.TaskAttemptSubmission) {
	s.attempts = append(s.attempts, sub)
}

func (s *StatsStore) Summary() models.StatsSummary {
	correct := 0

	for _, sub := range s.attempts {
		if sub.IsCorrect {
			correct++
		}
	}

	return models.StatsSummary{
		TotalAttempts:  len(s.attempts),
		CorrectCount:   correct,
		IncorrectCount: len(s.attempts) - correct,
	}
}