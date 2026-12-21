// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	commonCore "github.com/dedyf5/resik/core/common"
	trxEntity "github.com/dedyf5/resik/entities/transaction"
)

// OrganizationOmzetFromEntity converts a slice of organization revenue (omzet) entities
// into a slice of OrganizationOmzet response items with nested organization metadata.
func OrganizationOmzetFromEntity(src []trxEntity.OrganizationOmzet) []*OrganizationOmzet {
	res := make([]*OrganizationOmzet, 0, cap(src))
	for _, v := range src {
		res = append(res, &OrganizationOmzet{
			Organization: &commonCore.Organization{
				Id:   v.OrganizationPublicID.String32(),
				Name: v.OrganizationName,
			},
			Omzet:  v.Omzet,
			Period: v.Period,
		})
	}
	return res
}
