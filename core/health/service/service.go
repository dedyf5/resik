// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package service implements health probe evaluation logic for the health service.
package service

import (
	repo "github.com/dedyf5/resik/repositories/check"
)

// Service runs liveness and readiness probes across configured dependency checkers.
type Service struct {
	checkers []repo.ICheck
}

// New constructs a new health Service configured with the given dependency checkers.
func New(checkers []repo.ICheck) *Service {
	return &Service{
		checkers: checkers,
	}
}
