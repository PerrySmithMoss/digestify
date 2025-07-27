package service

import (
	"context"
	"errors"
	"time"
)

type HealthChecker interface {
	Ping(ctx context.Context) error
}

type HealthService struct {
	healthChecker HealthChecker
}

func NewHealthService(hc HealthChecker) *HealthService {
	return &HealthService{healthChecker: hc}
}

func (s *HealthService) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := s.healthChecker.Ping(ctx); err != nil {
		return errors.New("database unreachable")
	}

	return nil
}
