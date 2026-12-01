// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package mysql provides a GORM MySQL implementation of the organization and branch repository.
package mysql

import "gorm.io/gorm"

// OrganizationRepo accesses organization and branch records in MySQL using GORM.
type OrganizationRepo struct {
	DB *gorm.DB
}

// New creates a new OrganizationRepo backed by the provided GORM database connection
func New(db *gorm.DB) *OrganizationRepo {
	return &OrganizationRepo{
		DB: db,
	}
}
