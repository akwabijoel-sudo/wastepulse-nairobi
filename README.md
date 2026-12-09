# WastePulse

Smart bin telemetry, contamination detection, and route optimization built in Rust and Go for **Arbiter Hacks V1 (Rethinking Waste)**.

## Why I Built This
Watching waste collection in Nairobi, two things break the recycling chain before material ever reaches a sorting facility:
- **Contaminated loads:** One bin full of wet organic waste or mixed trash gets dumped into a clean PET plastic or aluminum truck load, ruining the whole batch.
- **Blind collection routes:** Trucks drive the same fixed loop every morning—stopping at bins that are 20% full while overflowing bins sit uncollected.

WastePulse fixes both by tracking fill level, weight, material purity, and methane concentration at each collection point, flagging bad batches before pickup, and routing trucks only to bins that actually need service.

## Architecture
- **edge-agent/ (Rust):** Simulates distributed smart bin nodes across Nairobi (Embakasi, Industrial Area, CBD, Kilimani, Westlands, Kasarani) and streams live telemetry over HTTP.
- **control-plane/ (Go):** Ingests sensor readings, flags bins with purity under 80% or methane above 500 ppm (ISOLATE BATCH), and runs a Haversine nearest-neighbor route optimizer from the Embakasi depot.
- **web/ (HTML/JS):** Live operator dashboard showing real-time fill bars, diversion weights, route savings, and manual buttons to test contamination alerts or dispatch pickups.

## Running It Locally
1. Start the Go backend:
   cd control-plane && go test -v ./... && go run main.go
   Open http://localhost:8080 in your browser.

2. Start the Rust sensor stream (in a second terminal):
   cd edge-agent && cargo run --release
