package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContaminationGatingAndRouteOptimization(t *testing.T) {
	state := NewState()
	srv := SetupServer(state, "../web")

	req := httptest.NewRequest(http.MethodPost, "/api/simulate-contamination/BIN-CBD-03", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	var updated BinTelemetry
	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if !updated.Contaminated || !updated.NeedsPickup {
		t.Fatalf("expected contaminated bin to require immediate isolation pickup: %+v", updated)
	}

	dispReq := httptest.NewRequest(http.MethodPost, "/api/dispatch/BIN-CBD-03", nil)
	dispRec := httptest.NewRecorder()
	srv.ServeHTTP(dispRec, dispReq)
	if dispRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on dispatch, got %d", dispRec.Code)
	}

	payload := bytes.NewBufferString(`{"bin_id":"BIN-WST-05","zone":"Westlands Sarit Point","material":"PET Plastic","lat":-1.2635,"lon":36.8024,"fill_percent":92.0,"weight_kg":165.0,"purity_score":95.0,"methane_ppm":90}`)
	telReq := httptest.NewRequest(http.MethodPost, "/api/telemetry", payload)
	telRec := httptest.NewRecorder()
	srv.ServeHTTP(telRec, telReq)
	if telRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on telemetry, got %d", telRec.Code)
	}

	routeReq := httptest.NewRequest(http.MethodGet, "/api/route", nil)
	routeRec := httptest.NewRecorder()
	srv.ServeHTTP(routeRec, routeReq)

	var plan RoutePlan
	if err := json.NewDecoder(routeRec.Body).Decode(&plan); err != nil {
		t.Fatalf("route decode failed: %v", err)
	}
	if plan.DistanceSavedKm <= 0 || len(plan.Stops) == 0 {
		t.Fatalf("expected positive route distance savings, got %+v", plan)
	}
}
