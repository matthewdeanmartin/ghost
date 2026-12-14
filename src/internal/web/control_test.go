package web

import (
	"net/http/httptest"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

func TestControlBoundaries(t *testing.T) {
	for _, observation := range []bool{true, false} {
		c := config.Default()
		c.Realm = config.RealmCanary
		if observation {
			c.Realm = config.RealmProd
		}
		s := Server{Cfg: c, observationOnly: observation}
		r := httptest.NewRequest("POST", "/", nil)
		if s.apiBackup(httptest.NewRecorder(), r) == nil || s.apiSwitchModel(httptest.NewRecorder(), r) == nil || s.provider("switch_model") || s.provider("backups") {
			t.Fatal("unexpected controls")
		}
	}
}
