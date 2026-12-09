use rand::{Rng, RngExt};
use serde::Serialize;
use std::thread;
use std::time::Duration;

#[derive(Serialize, Clone)]
struct BinTelemetry {
    bin_id: String,
    zone: String,
    material: String,
    lat: f64,
    lon: f64,
    fill_percent: f64,
    weight_kg: f64,
    purity_score: f64,
    methane_ppm: f64,
}

struct EdgeSensorNode {
    bin_id: &'static str,
    zone: &'static str,
    material: &'static str,
    lat: f64,
    lon: f64,
    fill: f64,
    weight: f64,
    purity: f64,
    methane: f64,
}

impl EdgeSensorNode {
    fn sample(&mut self, rng: &mut impl Rng) -> BinTelemetry {
        if self.fill >= 96.0 {
            self.fill = rng.random_range(12.0..25.0);
            self.weight = self.fill * 1.8;
            self.purity = rng.random_range(91.0..98.0);
            self.methane = rng.random_range(75.0..120.0);
        } else {
            let delta_fill = rng.random_range(1.5..6.5);
            self.fill = (self.fill + delta_fill).min(100.0);
            self.weight += delta_fill * rng.random_range(1.5..3.2);

            if rng.random_bool(0.15) {
                self.purity = (self.purity - rng.random_range(6.0..15.0)).max(55.0);
                self.methane = (self.methane + rng.random_range(80.0..190.0)).min(850.0);
            } else {
                self.purity = (self.purity + rng.random_range(0.5..2.5)).min(98.5);
                self.methane = (self.methane - rng.random_range(5.0..20.0)).max(70.0);
            }
        }

        BinTelemetry {
            bin_id: self.bin_id.to_string(),
            zone: self.zone.to_string(),
            material: self.material.to_string(),
            lat: self.lat,
            lon: self.lon,
            fill_percent: (self.fill * 10.0).round() / 10.0,
            weight_kg: (self.weight * 10.0).round() / 10.0,
            purity_score: (self.purity * 10.0).round() / 10.0,
            methane_ppm: self.methane.round(),
        }
    }
}

fn main() {
    let endpoint = std::env::var("CONTROL_PLANE_URL")
        .unwrap_or_else(|_| "http://localhost:8080/api/telemetry".to_string());

    let mut nodes = vec![
        EdgeSensorNode { bin_id: "BIN-EMB-01", zone: "Embakasi North Hub", material: "PET Plastic", lat: -1.3192, lon: 36.9150, fill: 78.0, weight: 132.0, purity: 94.0, methane: 110.0 },
        EdgeSensorNode { bin_id: "BIN-IND-02", zone: "Industrial Area MRF", material: "Aluminum & Metal", lat: -1.3031, lon: 36.8473, fill: 85.0, weight: 290.0, purity: 96.0, methane: 95.0 },
        EdgeSensorNode { bin_id: "BIN-CBD-03", zone: "CBD Moi Ave Drop-off", material: "E-Waste", lat: -1.2841, lon: 36.8235, fill: 58.0, weight: 82.0, purity: 91.0, methane: 85.0 },
        EdgeSensorNode { bin_id: "BIN-KIL-04", zone: "Kilimani Eco-Station", material: "HDPE & Cardboard", lat: -1.2895, lon: 36.7831, fill: 81.0, weight: 180.0, purity: 72.0, methane: 390.0 },
        EdgeSensorNode { bin_id: "BIN-WST-05", zone: "Westlands Sarit Point", material: "PET Plastic", lat: -1.2635, lon: 36.8024, fill: 42.0, weight: 68.0, purity: 95.0, methane: 90.0 },
        EdgeSensorNode { bin_id: "BIN-KAS-06", zone: "Kasarani Stadium Gate", material: "Organic Compost", lat: -1.2292, lon: 36.8908, fill: 83.0, weight: 245.0, purity: 88.0, methane: 540.0 },
    ];

    let mut rng = rand::rng();
    println!("🚀 WastePulse Rust Edge Agent streaming telemetry -> {}", endpoint);

    loop {
        let idx = rng.random_range(0..nodes.len());
        let reading = nodes[idx].sample(&mut rng);
        let payload = serde_json::to_string(&reading).expect("serialize telemetry");

        match ureq::post(&endpoint)
            .header("Content-Type", "application/json")
            .send(&payload)
        {
            Ok(_) => println!(
                "[EDGE TX] {} ({}) | Fill: {:.1}% | Purity: {:.1}% | Methane: {:.0} ppm",
                reading.bin_id, reading.zone, reading.fill_percent, reading.purity_score, reading.methane_ppm
            ),
            Err(e) => eprintln!("[EDGE ERR] Failed to reach control plane: {}", e),
        }

        thread::sleep(Duration::from_millis(1800));
    }
}
