package store

import "testing"

func TestFlattenNumericLeaves(t *testing.T) {
	data := map[string]any{
		"avg_snr":   float64(5.5),
		"observers": map[string]any{"count": float64(3)},
	}
	bars := FlattenNumeric(data)
	if len(bars) != 2 {
		t.Fatalf("expected 2 bars, got %d: %+v", len(bars), bars)
	}
}

func TestFlattenNumericHistogramBins(t *testing.T) {
	// mirrors the real shape returned by CoreScope's /api/analytics/rf
	data := map[string]any{
		"packetSizes": map[string]any{
			"bins": []any{
				map[string]any{"x": float64(6), "w": float64(9.04), "count": float64(7509)},
				map[string]any{"x": float64(15.04), "w": float64(9.04), "count": float64(30380)},
			},
		},
	}
	bars := FlattenNumeric(data)
	if len(bars) != 2 {
		t.Fatalf("expected 2 bin bars, got %d: %+v", len(bars), bars)
	}
	found := map[string]float64{}
	for _, b := range bars {
		found[b.Label] = b.Value
	}
	if found["6 to 15"] != 7509 {
		t.Fatalf("unexpected bars: %+v", found)
	}
	if bars[0].Label != "6 to 15" || bars[1].Label != "15 to 24" {
		t.Fatalf("expected bins to stay in original x-ascending array order, got %+v", bars)
	}
}

func TestFlattenNumericLabeledBuckets(t *testing.T) {
	data := map[string]any{
		"hop_counts": []any{
			map[string]any{"label": "1 hop", "count": float64(10)},
			map[string]any{"label": "2 hops", "count": float64(4)},
		},
	}
	bars := FlattenNumeric(data)
	if len(bars) != 2 {
		t.Fatalf("expected 2 bucket bars, got %d: %+v", len(bars), bars)
	}
	found := map[string]float64{}
	for _, b := range bars {
		found[b.Label] = b.Value
	}
	if found["1 hop"] != 10 || found["2 hops"] != 4 {
		t.Fatalf("unexpected bars: %+v", found)
	}
}
