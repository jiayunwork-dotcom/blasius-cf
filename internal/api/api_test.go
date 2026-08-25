package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"blasius-cf/internal/threshold"
)

func newTestServer() *Server {
	return New(Config{Addr: ":0", WebDir: "", ThresholdReL: threshold.DefaultReL})
}

func TestHandleLocalOK(t *testing.T) {
	s := newTestServer()
	body, _ := json.Marshal(map[string]float64{"U": 10, "nu": 1.5e-5, "x": 1})
	req := httptest.NewRequest(http.MethodPost, "/api/local", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var out map[string]float64
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["cf"] <= 0 || out["cf"] >= 1 {
		t.Errorf("cf out of range: %g", out["cf"])
	}
	if out["delta_star_over_theta"] < 2.5 || out["delta_star_over_theta"] > 2.7 {
		t.Errorf("ratio wrong: %g", out["delta_star_over_theta"])
	}
}

func TestHandleLocalInvalid(t *testing.T) {
	s := newTestServer()
	body, _ := json.Marshal(map[string]float64{"U": -1, "nu": 1.5e-5, "x": 1})
	req := httptest.NewRequest(http.MethodPost, "/api/local", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", rec.Code)
	}
}

func TestHandlePlateOK(t *testing.T) {
	s := newTestServer()
	body, _ := json.Marshal(map[string]float64{"U": 10, "nu": 1.5e-5, "L": 0.5})
	req := httptest.NewRequest(http.MethodPost, "/api/plate", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var out map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["C_F"] == nil {
		t.Error("missing C_F")
	}
}

func TestHandlePlateTransitioned(t *testing.T) {
	s := newTestServer()
	body, _ := json.Marshal(map[string]float64{"U": 10, "nu": 1.5e-5, "L": 1.0})
	req := httptest.NewRequest(http.MethodPost, "/api/plate", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422 for transitioned, got %d body %s", rec.Code, rec.Body.String())
	}
}

func TestHandleMethodNotAllowed(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/local", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rec.Code)
	}
}
