// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package service

import (
	dtoOrganization "github.com/dedyf5/resik/core/organization/dto"
	"github.com/dedyf5/resik/ctx"
	paramOrganization "github.com/dedyf5/resik/entities/organization/param"
	resPkg "github.com/dedyf5/resik/pkg/response"
)

// OrganizationGetByID retrieves an organization by its internal ID and attaches resolved
// creator and updater user details. It returns nil for both result and error when no
// organization record is found.
func (s *Service) OrganizationGetByID(ctx *ctx.Ctx, organizationID uint64) (*dtoOrganization.Organization, *resPkg.Status) {
	organization, err := s.organizationRepo.OrganizationGetByID(ctx, organizationID)
	if err != nil {
		return nil, err
	}

	if organization == nil {
		return nil, nil
	}

	users, err := s.userRepo.UsersGetByPublicIDs(ctx, organization.UniqueAllUserPublicIDs())
	if err != nil {
		return nil, err
	}

	res := dtoOrganization.OrganizationFromEntity(*organization, users.UniquePublicIDMap())
	return &res, nil
}

// OrganizationsGet retrieves a filtered and paginated list of organizations along with
// the total count and resolved author metadata, returning an empty result when
// no matching records exist.
func (s *Service) OrganizationsGet(param *paramOrganization.OrganizationsGet) (res *dtoOrganization.OrganizationsResult, err *resPkg.Status) {
	total, err := s.organizationRepo.OrganizationsGetTotal(param)
	if err != nil {
		return nil, err
	}

	if total == 0 {
		return &dtoOrganization.OrganizationsResultEmpty, nil
	}

	organizations, err := s.organizationRepo.OrganizationsGetData(param)
	if err != nil {
		return nil, err
	}

	if len(organizations) == 0 {
		return &dtoOrganization.OrganizationsResultEmpty, nil
	}

	users, err := s.userRepo.UsersGetByPublicIDs(
		param.Ctx,
		organizations.GetTableAuthors().UniqueAllUserPublicIDs(),
	)
	if err != nil {
		return nil, err
	}

	return &dtoOrganization.OrganizationsResult{
		Data:  dtoOrganization.OrganizationsFromEntity(organizations, users.UniquePublicIDMap()),
		Total: total,
	}, nil
}
