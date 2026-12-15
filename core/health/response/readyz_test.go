// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"errors"
	"testing"

	checkEntity "github.com/dedyf5/resik/entities/check"
)

func TestHealthReadyzCheckFromCheckDetail(t *testing.T) {
	t.Run("Return empty slice when input is nil or empty", func(t *testing.T) {
		got := HealthReadyzCheckFromCheckDetail(nil)
		if len(got) != 0 {
			t.Errorf("expected empty slice, got %+v", got)
		}
	})

	t.Run("Map check details with and without errors", func(t *testing.T) {
		errMsg := "connection refused"
		src := []checkEntity.CheckDetail{
			{
				Name:   "postgres",
				Status: checkEntity.StatusUp,
				Error:  nil,
			},
			{
				Name:   "redis",
				Status: checkEntity.StatusDown,
				Error:  errors.New(errMsg),
			},
		}

		got := HealthReadyzCheckFromCheckDetail(src)
		if length := len(got); length != 2 {
			t.Fatalf("length = %d, want 2", length)
		}
		if got[0].GetName() != "postgres" || got[0].GetStatus() != string(checkEntity.StatusUp) || got[0].GetError() != "" {
			t.Errorf("got[0] = %+v, want Name=postgres Status=up Error=empty string", got[0])
		}
		if got[1].GetName() != "redis" || got[1].GetStatus() != string(checkEntity.StatusDown) {
			t.Errorf("got[1] = %+v, want Name=redis Status=down", got[1])
		}
		if got[1].GetError() == "" {
			t.Error("expected non-empty Error for got[1], got empty string")
		}
		if got[1].GetError() != errMsg {
			t.Errorf("got[1].GetError() = %q, want %q", got[1].GetError(), errMsg)
		}
	})
}
