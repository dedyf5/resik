// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package service implements the business logic for the organization service.
package service

import (
	"github.com/dedyf5/resik/config"
	orgRepo "github.com/dedyf5/resik/repositories/organization"
	userRepo "github.com/dedyf5/resik/repositories/user"
)

// Service coordinates organization queries and enriches organization records with user metadata.
type Service struct {
	config           config.Config
	organizationRepo orgRepo.IOrganization
	userRepo         userRepo.IUser
}

// New constructs a new organization Service with the given configuration and
// repository dependencies.
func New(config config.Config, userRepo userRepo.IUser, organizationRepo orgRepo.IOrganization) *Service {
	return &Service{
		config:           config,
		userRepo:         userRepo,
		organizationRepo: organizationRepo,
	}
}
