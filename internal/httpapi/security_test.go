package httpapi

import (
	"aviamess/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginGuard(t *testing.T) {
	for _, bad := range []string{"", " ", strings.Repeat("x", 73), "pilot-test"} {
		if _, err := NewSecurity(bad, "pilot-test", 1); err == nil {
			t.Fatal("Некорректная конфигурация принята")
		}
	}
	auth, err := NewSecurity("admin-test", "pilot-test", 1)
	if err != nil {
		t.Fatal(err)
	}
	api := NewRouter(nil, auth, service.NewLogCrewNotifier(), []byte("spec"), "docs")
	for _, v := range []struct {
		path, name string
		want       int
	}{
		{"/swagger/", "", 200}, {"/openapi.yaml", "", 200}, {"/api/me", "", 401}, {"/api/reports/flights?status=planned", "pilot", 403}, {"/api/unknown", "admin", 403}, {"/api/me", "pilot", 200}, {"/api/flights", "pilot", 403},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, v.path, nil)
		if v.name != "" {
			r.SetBasicAuth(v.name, v.name+"-test")
		}
		api.ServeHTTP(w, r)
		if w.Code != v.want {
			t.Fatal(v, w.Code)
		}
	}
}
