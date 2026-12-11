// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package common

import (
	"fmt"

	"google.golang.org/grpc/codes"
)

type statusGetter interface {
	GetStatus() *Status
}

// StatusExtract pulls the Status message from en arbitrary object, typically a gRPC response.
// It returns nil if the object is nil or it does not implement GetStatus.
func StatusExtract(param any) *Status {
	if param == nil {
		return nil
	}

	if s, ok := param.(statusGetter); ok {
		return s.GetStatus()
	}

	return nil
}

// StatusCodePlus formats a gRPC status code with a ".1" subcode suffix.
func StatusCodePlus(code codes.Code) string {
	return fmt.Sprintf("%d.1", code)
}
