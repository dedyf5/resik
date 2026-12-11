// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package common

import commonEntity "github.com/dedyf5/resik/entities/common"

// ToRequestEntity converts a Lang protobuf message into a common request entity.
func (r *Lang) ToRequestEntity() commonEntity.Request {
	return commonEntity.Request{
		Lang: r.GetLang(),
	}
}
