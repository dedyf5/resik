// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"context"
	"fmt"
	"testing"

	"github.com/dedyf5/resik/ctx"
	langCtx "github.com/dedyf5/resik/ctx/lang"
	"github.com/dedyf5/resik/ctx/log"
	"golang.org/x/text/language"
)

func newCtx() *ctx.Ctx {
	context := context.WithValue(
		context.Background(),
		langCtx.ContextKey,
		langCtx.NewLangLocaleDir(
			language.English,
			&language.Indonesian,
			"id",
			fmt.Sprintf("%s%s", "../../../", langCtx.LocaleDir),
		),
	)
	c, _ := ctx.NewCtx(context, &log.Log{})
	return c
}

func TestLoginPost_ToParam(t *testing.T) {
	t.Run("Map context and credentials to auth param", func(t *testing.T) {
		testCtx := newCtx()
		username := "shiina"
		password := "secret"

		req := &LoginPost{
			Username: username,
			Password: password,
		}

		got := req.ToParam(testCtx)
		if got.Ctx != testCtx {
			t.Errorf("Ctx = %v, want %v", got.Ctx, testCtx)
		}
		if got.Username != username {
			t.Errorf("Username = %s, want %s", got.Username, username)
		}
		if got.Password != password {
			t.Errorf("Password = %s, want %s", got.Password, password)
		}
	})

	t.Run("Handle nil or empty credentials", func(t *testing.T) {
		testCtx := newCtx()
		req := &LoginPost{}

		got := req.ToParam(testCtx)
		if got.Ctx != testCtx {
			t.Errorf("Ctx = %v, want %v", got.Ctx, testCtx)
		}
		if got.Username != "" {
			t.Errorf("Username = %s, want empty string", got.Username)
		}
		if got.Password != "" {
			t.Errorf("Password = %s, want empty string", got.Password)
		}
	})
}
