// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package general

import (
	"reflect"
	"testing"

	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/ctx"
	logCtx "github.com/dedyf5/resik/ctx/log"
)

func TestNew(t *testing.T) {
	cfg := config.Config{}
	logger := &logCtx.Log{}

	h := New(cfg, logger)
	if h == nil {
		t.Fatal("expected non-nil GeneralHandler, got nil")
	}
	if h.log != logger {
		t.Errorf("log = %v, want %v", h.log, logger)
	}
	if !reflect.DeepEqual(h.config, cfg) {
		t.Errorf("config = %+v, want %+v", h.config, cfg)
	}
	if h.newCtx == nil {
		t.Fatalf("expected non-nil newCtx, got nil")
	}
	if reflect.ValueOf(h.newCtx).Pointer() != reflect.ValueOf(ctx.NewCtx).Pointer() {
		t.Error("expected newCtx to default to ctx.NewCtx")
	}
}
