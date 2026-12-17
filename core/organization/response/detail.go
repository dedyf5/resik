// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"time"

	commonCore "github.com/dedyf5/resik/core/common"
	dtoOrganization "github.com/dedyf5/resik/core/organization/dto"
)

// OrganizationDetailFromDTO maps an organization DTO into an OrganizationDetail protobuf message,
// formatting timestamps in RFC3339 and returning nil when src is nil.
func OrganizationDetailFromDTO(src *dtoOrganization.Organization) *OrganizationDetail {
	if src == nil {
		return nil
	}

	return &OrganizationDetail{
		Id:          src.PublicID.String32(),
		Name:        src.Name,
		Description: src.Description,
		CreatedAt:   src.CreatedAt.Format(time.RFC3339),
		Creator:     commonCore.UserFromUserEntity(src.Creator),
		UpdatedAt:   src.UpdatedAt.Format(time.RFC3339),
		Updater:     commonCore.UserFromUserEntity(src.Updater),
	}
}
