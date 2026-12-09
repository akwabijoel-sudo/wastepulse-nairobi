package main

import (
	"encoding/json"
	"log/slog"
	"math"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type BinTelemetry struct {
	BinID        string    `json:"bin_id"`
	Zone         string    `json:"zone"`
	Material     string    `json:"material"`
	Lat          float64   `json:"lat"`
	Lon          float64   `json:"lon"`
	FillPercent  float64   `json:"fill_percent"`
	WeightKg     float64   `json:"weight_kg"`
	PurityScore  float64   `json:"purity_score"`
	MethanePPM   float64   `json:"methane_ppm"`
	Contaminated bool      `json:"contaminated"`
	NeedsPickup  bool      `json:"needs_pickup"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RouteStop struct {
	Order        int     `json:"order"`
	BinID        string  `json:"bin_id"`
	Zone         string  `json:"zone"`
	Material     string  `json:"material"`
	FillPercent  float64 `json:"fill_percent"`
	WeightKg     float64 `json:"weight_kg"`
	Contaminated bool    `json:"contaminated"`
	LegKm        float64 `json:"leg_km"`
}

type RoutePlan struct {
	DepotName         string      `json:"depot_name"`
	Stops             []RouteStop `json:"stops"`
	OptimizedKm       float64     `json:"optimized_km"`
	UnoptimizedKm     float64     `json:"unoptimized_km"`
	DistanceSavedKm   float64     `json:"distance_saved_km"`
	CO2SavedKg        float64     `json:"co2_saved_kg"`
	DivertedWeightKg  float64     `json:"diverted_weight_kg"`
	ContaminatedCount int         `json:"contaminated_count"`
}

type State struct {
	mu   sync.RWMutex
	bins map[string]BinTelemetry
}

func NewState() *State {
	now := time.Now().UTC()
	initial := []BinTelemetry{
		{BinID: "BIN-EMB-01", Zone: "Embakasi North Hub", Material: "PET Plastic", Lat: -1.3192, Lon: 36.9150, FillPercent: 84, WeightKg: 142.5, PurityScore: 94.0, MethanePPM: 110, NeedsPickup: true, UpdatedAt: now},
		{BinID: "BIN-IND-02", Zone: "Industrial Area MRF", Material: "Aluminum & Metal", Lat: -1.3031, Lon: 36.8473, FillPercent: 91, WeightKg: 310.0, PurityScore: 96.5, MethanePPM: 95, NeedsPickup: true, UpdatedAt: now},
		{BinID: "BIN-CBD-03", Zone: "CBD Moi Ave Drop-off", Material: "E-Waste", Lat: -1.2841, Lon: 36.8235, FillPercent: 62, WeightKg: 88.0, PurityScore: 91.0, MethanePPM: 85, NeedsPickup: false, UpdatedAt: now},
		{BinID: "BIN-KIL-04", Zone: "Kilimani Eco-Station", Material: "HDPE & Cardboard", Lat: -1.2895, Lon: 36.7831, FillPercent: 87, WeightKg: 195.0, PurityScore: 68.0, MethanePPM: 420, Contaminated: true, NeedsPickup: true, UpdatedAt: now},
		{BinID: "BIN-WST-05", Zone: "Westlands Sarit Point", Material: "PET Plastic", Lat: -1.2635, Lon: 36.8024, FillPercent: 45, WeightKg: 74.0, PurityScore: 95.0, MethanePPM: 90, NeedsPickup: false, UpdatedAt: now},
		{BinID: "BIN-KAS-06", Zone: "Kasarani Stadium Gate", Material: "Organic Compost", Lat: -1.2292, Lon: 36.8908, FillPercent: 89, WeightKg: 260.0, PurityScore: 88.5, MethanePPM: 610, Contaminated: true, NeedsPickup: true, UpdatedAt: now},
	}
	m := make(map[string]BinTelemetry, len(initial))
	for _, b := range initial {
		m[b.BinID] = b
	}
	return &State{bins: m}
}

func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return r * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func (s *State) Update(t BinTelemetry) BinTelemetry {
	t.Contaminated = t.PurityScore < 80.0 || t.MethanePPM > 500.0
	t.NeedsPickup = t.FillPercent >= 80.0 || t.Contaminated
	t.UpdatedAt = time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.bins[t.BinID] = t
	return t
}

func (s *State) DispatchPickup(binID string) (BinTelemetry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bins[binID]
	if !ok {
		return BinTelemetry{}, false
	}
	b.FillPercent = 10.0
	b.WeightKg = 18.0
	b.PurityScore = 96.0
	b.MethanePPM = 85.0
	b.Contaminated = false
	b.NeedsPickup = false
	b.UpdatedAt = time.Now().UTC()
	s.bins[binID] = b
	return b, true
}

func (s *State) InjectContamination(binID string) (BinTelemetry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bins[binID]
	if !ok {
		return BinTelemetry{}, false
	}
	b.PurityScore = 61.5
	b.MethanePPM = 640.0
	b.Contaminated = true
	b.NeedsPickup = true
	b.UpdatedAt = time.Now().UTC()
	s.bins[binID] = b
	return b, true
}

func (s *State) List() []BinTelemetry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]BinTelemetry, 0, len(s.bins))
	for _, b := range s.bins {
		out = append(out, b)
	}
	return out
}

func (s *State) OptimizeRoute() RoutePlan {
	s.mu.RLock()
	all := make([]BinTelemetry, 0, len(s.bins))
	var urgent []BinTelemetry
	var divertedKg float64
	var contaminatedCount int

	for _, b := range s.bins {
		all = append(all, b)
		if !b.Contaminated {
			divertedKg += b.WeightKg
		} else {
			contaminatedCount++
		}
		if b.NeedsPickup {
			urgent = append(urgent, b)
		}
	}
	s.mu.RUnlock()

	sort.Slice(all, func(i, j int) bool { return all[i].BinID < all[j].BinID })
	depotLat, depotLon := -1.3250, 36.8850

	unoptKm := 0.0
	curLat, curLon := depotLat, depotLon
	for _, b := range all {
		unoptKm += haversineKm(curLat, curLon, b.Lat, b.Lon)
		curLat, curLon = b.Lat, b.Lon
	}
	if len(all) > 0 {
		unoptKm += haversineKm(curLat, curLon, depotLat, depotLon)
	}

	visited := make([]bool, len(urgent))
	stops := make([]RouteStop, 0, len(urgent))
	optKm := 0.0
	curLat, curLon = depotLat, depotLon

	for step := 0; step < len(urgent); step++ {
		bestIdx := -1
		bestDist := math.MaxFloat64
		for i, cand := range urgent {
			if visited[i] {
				continue
			}
			d := haversineKm(curLat, curLon, cand.Lat, cand.Lon)
			if d < bestDist {
				bestDist = d
				bestIdx = i
			}
		}
		visited[bestIdx] = true
		chosen := urgent[bestIdx]
		optKm += bestDist
		curLat, curLon = chosen.Lat, chosen.Lon
		stops = append(stops, RouteStop{
			Order:        step + 1,
			BinID:        chosen.BinID,
			Zone:         chosen.Zone,
			Material:     chosen.Material,
			FillPercent:  chosen.FillPercent,
			WeightKg:     chosen.WeightKg,
			Contaminated: chosen.Contaminated,
			LegKm:        math.Round(bestDist*100) / 100,
		})
	}
	if len(urgent) > 0 {
		optKm += haversineKm(curLat, curLon, depotLat, depotLon)
	}

	savedKm := math.Max(0, unoptKm-optKm)
	co2Saved := (savedKm * 0.85) + (divertedKg * 0.15)

	return RoutePlan{
		DepotName:         "Embakasi Central Sorting Depot",
		Stops:             stops,
		OptimizedKm:       math.Round(optKm*100) / 100,
		UnoptimizedKm:     math.Round(unoptKm*100) / 100,
		DistanceSavedKm:   math.Round(savedKm*100) / 100,
		CO2SavedKg:        math.Round(co2Saved*10) / 10,
		DivertedWeightKg:  math.Round(divertedKg*10) / 10,
		ContaminatedCount: contaminatedCount,
	}
}

func SetupServer(state *State, webDir string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/bins", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(state.List())
	})

	mux.HandleFunc("POST /api/telemetry", func(w http.ResponseWriter, r *http.Request) {
		var incoming BinTelemetry
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil || incoming.BinID == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid telemetry payload"})
			return
		}
		updated := state.Update(incoming)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(updated)
	})

	mux.HandleFunc("POST /api/dispatch/{binID}", func(w http.ResponseWriter, r *http.Request) {
		binID := r.PathValue("binID")
		updated, ok := state.DispatchPickup(binID)
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(updated)
	})

	mux.HandleFunc("POST /api/simulate-contamination/{binID}", func(w http.ResponseWriter, r *http.Request) {
		binID := r.PathValue("binID")
		updated, ok := state.InjectContamination(binID)
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(updated)
	})

	mux.HandleFunc("GET /api/route", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(state.OptimizeRoute())
	})

	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return mux
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	webDir := os.Getenv("WEB_DIR")
	if webDir == "" {
		webDir = "../web"
	}

	state := NewState()
	logger.Info("WastePulse control plane running", "port", port, "url", "http://localhost:"+port)
	if err := http.ListenAndServe(":"+port, SetupServer(state, webDir)); err != nil {
		logger.Error("server exited", "error", err)
		os.Exit(1)
	}
}
