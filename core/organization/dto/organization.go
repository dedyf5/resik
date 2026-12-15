// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package dto provides data transfer objects and entity mappers for the organization service.
package dto

import (
	"github.com/dedyf5/resik/entities/organization"
	"github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

// Organization represents an organization entity enriched with resolved creator
// and updater user details.
type Organization struct {
	organization.Organization
	Creator *user.User `json:"creator"`
	Updater *user.User `json:"updater"`
}

// OrganizationFromEntity maps an organization entity into a dto.Organization and
// attaches matching creator and updater users from users when present.
func OrganizationFromEntity(data organization.Organization, users map[uuidPkg.UUIDV7]user.User) Organization {
	var creator, updater *user.User

	if u, ok := users[data.CreatedByPublicID]; ok {
		creator = &u
	}
	if u, ok := users[data.UpdatedByPublicID]; ok {
		updater = &u
	}

	return Organization{
		Organization: data,
		Creator:      creator,
		Updater:      updater,
	}
}

// Organizations represents a slice of Organization DTOs.
type Organizations []Organization

// OrganizationsFromEntity converts a slice of organization entities into
// Organizations DTOs, returning en empty non-nil slice when data is empty.
func OrganizationsFromEntity(data organization.Organizations, users map[uuidPkg.UUIDV7]user.User) Organizations {
	n := len(data)
	if n == 0 {
		return Organizations{}
	}

	res := make(Organizations, n)

	for i, m := range data {
		res[i] = OrganizationFromEntity(m, users)
	}

	return res
}

// OrganizationsResult holds a paginated or filtered list of organizations along with
// the total matching record count.
type OrganizationsResult struct {
	Data  Organizations `json:"data"`
	Total int64         `json:"total"`
}

var (
	// OrganizationsResultEmpty represents an empty OrganizationsResult with an
	// initialized empty Data slice and zero Total.
	OrganizationsResultEmpty = OrganizationsResult{
		Data: Organizations{},
	}
)
