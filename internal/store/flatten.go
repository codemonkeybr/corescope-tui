package store

import "fmt"

// Bar is one renderable row of a generic bar chart.
type Bar struct {
	Label string
	Value float64
}

// FlattenNumeric walks an arbitrary decoded-JSON value (as produced by
// encoding/json into `any`) and collects every numeric leaf as a labeled
// bar, plus every array of histogram-bucket-shaped objects as its own bar
// group. CoreScope's analytics endpoint schemas aren't pinned down here, so
// rendering generically means the analytics view stays useful even if exact
// field names differ from what we guessed.
//
// Bars are returned in discovery order rather than re-sorted: real
// histogram endpoints (e.g. /api/analytics/rf) emit bins as an
// already-x-ordered array, and a naive alphabetical sort of the resulting
// labels scrambles that (and mangles negative-number ranges in particular).
// The only place order isn't stable is sibling keys of a JSON object, since
// Go intentionally randomizes map iteration order — an acceptable tradeoff
// since those are a handful of scalar rows, not a multi-bucket histogram.
func FlattenNumeric(v any) []Bar {
	var bars []Bar
	walk("", v, &bars)
	return bars
}

func walk(prefix string, v any, out *[]Bar) {
	switch t := v.(type) {
	case float64:
		if prefix != "" {
			*out = append(*out, Bar{Label: prefix, Value: t})
		}
	case map[string]any:
		if label, count, ok := asLabeledCount(t); ok {
			*out = append(*out, Bar{Label: label, Value: count})
			return
		}
		for k, val := range t {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			walk(key, val, out)
		}
	case []any:
		for i, item := range t {
			key := fmt.Sprintf("%s[%d]", prefix, i)
			walk(key, item, out)
		}
	}
}

// asLabeledCount recognizes two histogram-bucket shapes CoreScope uses and
// turns either into a single bar rather than several loose numeric fields:
//   - named buckets:    {"label"/"name"/"bucket"/"key": "...", "count"/"value"/"total": N}
//   - numeric bins:     {"x": start, "w": width, "count"/"value": N} (e.g. /api/analytics/rf)
func asLabeledCount(m map[string]any) (string, float64, bool) {
	if label, ok := stringLabel(m); ok {
		if count, ok := numericField(m, "count", "value", "total"); ok {
			return label, count, true
		}
	}
	if x, ok := numericField(m, "x"); ok {
		if count, ok := numericField(m, "count", "value"); ok {
			if w, ok := numericField(m, "w"); ok {
				return fmt.Sprintf("%.0f to %.0f", x, x+w), count, true
			}
			return fmt.Sprintf("%.0f", x), count, true
		}
	}
	return "", 0, false
}

func stringLabel(m map[string]any) (string, bool) {
	for _, k := range []string{"label", "name", "bucket", "key"} {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s, true
			}
		}
	}
	return "", false
}

func numericField(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if f, ok := v.(float64); ok {
				return f, true
			}
		}
	}
	return 0, false
}
