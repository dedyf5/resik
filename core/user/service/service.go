// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package service provides the core business logic for user authentication and access token
// generation.
package service

import (
	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/pkg/hash"
	userRepo "github.com/dedyf5/resik/repositories/user"
)

// Service implements user authentication operations using a user repository, password hasher,
// and application configuration.
type Service struct {
	userRepo userRepo.IUser
	hasher   hash.IHash
	config   config.Config
}

// New creates a new user Service instance configured with the given user repository,
// password hasher, and application config.
func New(userRepo userRepo.IUser, hasher hash.IHash, config config.Config) *Service {
	return &Service{
		userRepo: userRepo,
		hasher:   hasher,
		config:   config,
	}
}
