// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package common

import (
	"testing"

	commonEntity "github.com/dedyf5/resik/entities/common"
)

func TestLang_ToRequestEntity(t *testing.T) {
	t.Run("Return empty Lang when receiver is nil", func(t *testing.T) {
		var l *Lang

		got := l.ToRequestEntity()
		want := commonEntity.Request{}
		if got != want {
			t.Errorf("ToRequestEntity() = %+v; want %+v", got, want)
		}
	})

	t.Run("Return empty Lang when Lang field is empty", func(t *testing.T) {
		l := &Lang{}

		got := l.ToRequestEntity()
		want := commonEntity.Request{}
		if got != want {
			t.Errorf("ToRequestEntity() = %+v; want %+v", got, want)
		}
	})

	t.Run("Map Lang value to request entity", func(t *testing.T) {
		l := &Lang{Lang: "id"}

		got := l.ToRequestEntity()
		want := commonEntity.Request{
			Lang: "id",
		}
		if got != want {
			t.Errorf("ToRequestEntity() = %+v; want %+v", got, want)
		}
	})
}
