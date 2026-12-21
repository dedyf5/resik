// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package service provides the core business logic for managing transactions and querying
// organization and branch revenue (omzet) data.
package service

import (
	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/internal/identity"
	orgRepo "github.com/dedyf5/resik/repositories/organization"
	trxRepo "github.com/dedyf5/resik/repositories/transaction"
	userRepo "github.com/dedyf5/resik/repositories/user"
)

// Service implements transaction business logic and coordinates access control and presistence
// across organization, transaction, and user repositories.
type Service struct {
	config   config.Config
	resolver identity.IdentityResolver

	organizationRepo orgRepo.IOrganization
	transactionRepo  trxRepo.ITransaction
	userRepo         userRepo.IUser
}

// New creates a transaction Service instance configured with the given application config,
// identity resolver, and repository dependencies.
func New(config config.Config, resolver identity.IdentityResolver, organizationRepo orgRepo.IOrganization, transactionRepo trxRepo.ITransaction, userRepo userRepo.IUser) *Service {
	return &Service{
		config:           config,
		resolver:         resolver,
		organizationRepo: organizationRepo,
		transactionRepo:  transactionRepo,
		userRepo:         userRepo,
	}
}
