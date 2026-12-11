// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package common

import (
	"testing"

	"google.golang.org/grpc/codes"
)

type stubStatusResponse struct {
	status *Status
}

func (s *stubStatusResponse) GetStatus() *Status {
	if s == nil {
		return nil
	}
	return s.status
}

func TestStatusExtract(t *testing.T) {
	t.Run("Return nil when param is nil", func(t *testing.T) {
		if got := StatusExtract(nil); got != nil {
			t.Errorf("StatusExtract(nil) = %+v; want nil", got)
		}
	})

	t.Run("Return nil when param does not implement statusGetter", func(t *testing.T) {
		if got := StatusExtract("not-a-status-getter"); got != nil {
			t.Errorf("StatusExtract(string) = %+v; want nil", got)
		}
	})

	t.Run("Return nil when GetStatus returns nil", func(t *testing.T) {
		resp := &stubStatusResponse{status: nil}
		if got := StatusExtract(resp); got != nil {
			t.Errorf("StatusExtract(nil status) = %+v; want nil", got)
		}
	})

	t.Run("Return Status when param implements GetStatus", func(t *testing.T) {
		want := &Status{
			Code:    "200",
			Message: "OK",
		}
		resp := &stubStatusResponse{status: want}

		got := StatusExtract(resp)
		if got == nil {
			t.Error("expected non-nil status, got nil")
		}
		if got.GetCode() != want.GetCode() || got.GetMessage() != want.GetMessage() {
			t.Errorf("StatusExtract() = %+v; want %+v", got, want)
		}
	})
}

func TestStatusCodePlus(t *testing.T) {
	tests := []struct {
		name string
		code codes.Code
		want string
	}{
		{
			name: "OK code",
			code: codes.OK,
			want: "0.1",
		},
		{
			name: "InvalidArgument code",
			code: codes.InvalidArgument,
			want: "3.1",
		},
		{
			name: "Internal code",
			code: codes.Internal,
			want: "13.1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := StatusCodePlus(tc.code); got != tc.want {
				t.Errorf("StatusCodePlus(%v) = %q; want %q", tc.code, got, tc.want)
			}
		})
	}
}
