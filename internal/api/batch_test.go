package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"mikrotik-monitor/internal/auth"
	"mikrotik-monitor/internal/models"
)

func openAPITestDB(t *testing.T) *models.DB {
	t.Helper()
	db, err := models.Open(filepath.Join(t.TempDir(), "api.db"), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func withRole(r *http.Request, role string) *http.Request {
	ctx := context.WithValue(r.Context(), auth.UserContextKey, &auth.Claims{Role: role, UserID: 1})
	return r.WithContext(ctx)
}

func TestBatchDevicesHandler(t *testing.T) {
	db := openAPITestDB(t)
	a, err := db.CreateDevice(models.DeviceInput{Name: "a", Host: "10.0.0.2", Username: "u", Password: "p", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	b, err := db.CreateDevice(models.DeviceInput{Name: "b", Host: "10.0.0.3", Username: "u", Password: "p", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{DB: db}

	viewer := httptest.NewRequest(http.MethodPost, "/devices/batch", strings.NewReader(`{"ids":[1],"action":"disable"}`))
	viewer = withRole(viewer, "viewer")
	rr := httptest.NewRecorder()
	srv.batchDevices(rr, viewer)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("viewer status %d %s", rr.Code, rr.Body.String())
	}

	body := `{"ids":[` + strconv.FormatInt(a.ID, 10) + `,` + strconv.FormatInt(b.ID, 10) + `],"action":"disable"}`
	req := withRole(httptest.NewRequest(http.MethodPost, "/devices/batch", strings.NewReader(body)), "admin")
	rr = httptest.NewRecorder()
	srv.batchDevices(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("disable status %d %s", rr.Code, rr.Body.String())
	}
	for _, id := range []int64{a.ID, b.ID} {
		dev, err := db.GetDevice(id)
		if err != nil {
			t.Fatal(err)
		}
		if dev.Enabled {
			t.Fatalf("device %d still enabled", id)
		}
	}

	bad := withRole(httptest.NewRequest(http.MethodPost, "/devices/batch", strings.NewReader(`{"ids":[1],"action":"nope"}`)), "admin")
	rr = httptest.NewRecorder()
	srv.batchDevices(rr, bad)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("bad action status %d", rr.Code)
	}

	del := withRole(httptest.NewRequest(http.MethodPost, "/devices/batch", strings.NewReader(`{"ids":[`+strconv.FormatInt(a.ID, 10)+`],"action":"delete"}`)), "admin")
	rr = httptest.NewRecorder()
	srv.batchDevices(rr, del)
	if rr.Code != http.StatusOK {
		t.Fatalf("delete status %d %s", rr.Code, rr.Body.String())
	}
	if _, err := db.GetDevice(a.ID); err == nil {
		t.Fatal("device still exists")
	}
	if _, err := db.GetDevice(b.ID); err != nil {
		t.Fatal(err)
	}
}

func TestBatchRouteNotCapturedByID(t *testing.T) {
	db := openAPITestDB(t)
	dev, err := db.CreateDevice(models.DeviceInput{Name: "a", Host: "10.0.0.4", Username: "u", Password: "p", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{DB: db}
	r := chi.NewRouter()
	r.Post("/devices/batch", srv.batchDevices)
	r.Post("/devices/{id}/copy", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	r.Post("/alert-rules/batch", srv.batchRules)
	r.Put("/alert-rules/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})

	req := withRole(httptest.NewRequest(http.MethodPost, "/devices/batch", strings.NewReader(`{"ids":[`+strconv.FormatInt(dev.ID, 10)+`],"action":"disable"}`)), "admin")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("devices batch routed wrong: %d %s", rr.Code, rr.Body.String())
	}

	rule, err := db.CreateAlertRule(models.AlertRuleInput{
		DeviceID: dev.ID, Direction: "rx", Condition: "above", ThresholdBps: 1000, NotifyWhatsApp: true, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	req = withRole(httptest.NewRequest(http.MethodPost, "/alert-rules/batch", strings.NewReader(`{"ids":[`+strconv.FormatInt(rule.ID, 10)+`],"action":"disable"}`)), "admin")
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("rules batch routed wrong: %d %s", rr.Code, rr.Body.String())
	}
	got, err := db.GetAlertRule(rule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled {
		t.Fatal("rule still enabled")
	}
}
