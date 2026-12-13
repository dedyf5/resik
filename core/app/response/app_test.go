// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"context"
	"fmt"
	"testing"

	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/ctx"
	langCtx "github.com/dedyf5/resik/ctx/lang"
	commonEntity "github.com/dedyf5/resik/entities/common"
	"golang.org/x/text/language"
)

func newContext(langDefault language.Tag, langReq *language.Tag, langAccept string) context.Context {
	return context.WithValue(
		context.Background(),
		langCtx.ContextKey,
		langCtx.NewLangLocaleDir(
			langDefault,
			langReq,
			langAccept,
			fmt.Sprintf("%s%s", "../../../", langCtx.LocaleDir),
		),
	)
}

func TestAppMap(t *testing.T) {
	t.Run("Map app metadata and language fields when LangReq is nil", func(t *testing.T) {
		defaultLang := language.English
		c := newContext(defaultLang, nil, "")
		testCtx, err := ctx.NewCtx(c, nil)
		if err != nil {
			t.Fatalf("failed to create test context: %v", err)
		}

		cfg := config.Config{}
		cfg.Module.Name = "app-service"
		cfg.Module.LangDefault = defaultLang

		req := &commonEntity.Request{}

		got := AppMap(testCtx, cfg, req)
		if got == nil {
			t.Fatal("expected non-nil App response, got nil")
		}
		if got.GetApp() != cfg.App.Name() {
			t.Errorf("App = %q; want %q", got.GetApp(), cfg.App.Name())
		}
		if got.GetVersion() != cfg.App.Version() {
			t.Errorf("Version = %q; want %q", got.GetVersion(), cfg.App.Version())
		}
		if got.GetModule() == nil {
			t.Errorf("expected non-nil Module, got nil")
		}
		if got.GetModule().GetName() != cfg.Module.Name {
			t.Errorf("Module.Name = %q; want %q", got.GetModule().GetName(), cfg.Module.Name)
		}
		if got.GetModule().GetType() != cfg.Module.Type.String() {
			t.Errorf("Module.Type = %q; want %q", got.GetModule().GetType(), cfg.Module.Type.String())
		}
		if got.GetLang() == nil {
			t.Fatal("expected non-nil Lang, got nil")
		}
		if got.GetLang().GetRequest() != "" {
			t.Errorf("Lang.Request = %q; want empty string", got.GetLang().GetRequest())
		}
		if got.GetLang().GetDefault() != defaultLang.String() {
			t.Errorf("Lang.Default = %q; want %q", got.GetLang().GetDefault(), defaultLang.String())
		}
		if got.GetLang().GetCurrent() == "" {
			t.Error("expected non-empty Lang.Current, got empty")
		}
	})

	t.Run("Map requested language code when LangReq is set", func(t *testing.T) {
		defaultLang := language.English
		reqLang := language.Indonesian
		c := newContext(defaultLang, &reqLang, "")
		testCtx, err := ctx.NewCtx(c, nil)
		if err != nil {
			t.Fatalf("failed to create test context: %v", err)
		}

		cfg := config.Config{}
		cfg.Module.Name = "app-service"
		cfg.Module.LangDefault = defaultLang

		req := &commonEntity.Request{}

		got := AppMap(testCtx, cfg, req)
		if got == nil || got.GetLang() == nil {
			t.Fatalf("expected non-nil App and Lang responses")
		}
		if got.GetLang().GetRequest() != reqLang.String() {
			t.Errorf("Lang.Request = %q; want %q", got.GetLang().GetRequest(), reqLang.String())
		}
		if got.GetLang().GetCurrent() != reqLang.String() {
			t.Errorf("Lang.Current = %q; want %q", got.GetLang().GetCurrent(), reqLang.String())
		}
	})
}
