package main

import (
	"encoding/json"
	"testing"
)

// TestResponseParsing tests the JSON response parsing for Niri IPC
func TestResponseParsing(t *testing.T) {
	// Test with map format (what Niri actually sends)
	mapFormat := `{
		"Ok": {
			"Outputs": {
				"HDMI-1": {
					"name": "HDMI-1",
					"make": "Dell",
					"model": "U2520D",
					"serial": "ABC123",
					"modes": [
						{"width": 1920, "height": 1080, "refresh_rate": 60000, "is_preferred": true}
					],
					"current_mode": 0,
					"logical": {
						"x": 0,
						"y": 0,
						"width": 1920,
						"height": 1080,
						"scale": 1.0,
						"transform": "Normal"
					},
					"vrr_supported": false,
					"vrr_enabled": false
				}
			}
		}
	}`

	var resp struct {
		Ok struct {
			Outputs map[string]NiriOutput `json:"Outputs"`
		} `json:"Ok"`
		Err string `json:"Err"`
	}

	err := json.Unmarshal([]byte(mapFormat), &resp)
	if err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if len(resp.Ok.Outputs) != 1 {
		t.Fatalf("Expected 1 output, got %d", len(resp.Ok.Outputs))
	}

	for name, output := range resp.Ok.Outputs {
		if name != "HDMI-1" {
			t.Fatalf("Expected output name HDMI-1, got %s", name)
		}
		if output.Make != "Dell" {
			t.Fatalf("Expected make Dell, got %s", output.Make)
		}
		t.Logf("✓ Successfully parsed output: %s (%s %s)", name, output.Make, output.Model)
	}
}

// BenchmarkResponseParsing benchmarks the parsing
func BenchmarkResponseParsing(b *testing.B) {
	mapFormat := `{
		"Ok": {
			"Outputs": {
				"HDMI-1": {
					"name": "HDMI-1",
					"make": "Dell",
					"model": "U2520D",
					"modes": [
						{"width": 1920, "height": 1080, "refresh_rate": 60000, "is_preferred": true}
					],
					"current_mode": 0,
					"logical": {
						"x": 0,
						"y": 0,
						"width": 1920,
						"height": 1080,
						"scale": 1.0,
						"transform": "Normal"
					},
					"vrr_supported": false,
					"vrr_enabled": false
				}
			}
		}
	}`

	for i := 0; i < b.N; i++ {
		var resp struct {
			Ok struct {
				Outputs map[string]NiriOutput `json:"Outputs"`
			} `json:"Ok"`
			Err string `json:"Err"`
		}
		json.Unmarshal([]byte(mapFormat), &resp)
	}
}
