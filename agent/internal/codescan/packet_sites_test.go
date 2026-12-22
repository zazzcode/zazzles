package codescan

import (
	"encoding/json"
	"testing"
)

// TestPacketSitesNeedAnOperation holds that a sink without a byte range or a
// file digest is no operation, as the scanner's OperationOf says: two
// settings without a range in one file (lines 6 and 10) share no packet v2
// site and are not each other's v1 same_operation. Given the same byte span,
// the same two records do share a site, so the check is not vacuous; with
// that span and an empty digest, they share none again.
func TestPacketSitesNeedAnOperation(t *testing.T) {
	t.Parallel()
	rangeless := readTestFile(t, settingCaptureRoot, "capture-php-rangeless.json")
	const file = "config/packages/framework.yaml"
	var doc map[string]any
	if err := json.Unmarshal(rangeless, &doc); err != nil {
		t.Fatal(err)
	}
	// byteless holds the use IDs of the sinks without bytes in file.
	byteless := map[string]bool{}
	var lines []float64
	for _, v := range doc["uses"].([]any) {
		u := v.(map[string]any)
		s := u["sink"].(map[string]any)["span"].(map[string]any)
		if s["file"] == file && s["start_byte"].(float64) >= s["end_byte"].(float64) {
			byteless[u["id"].(string)] = true
			lines = append(lines, s["start_line"].(float64))
		}
	}
	if len(lines) != 2 || lines[0] == lines[1] {
		t.Fatalf("the capture has sinks without bytes in %s at lines %v, want two lines", file, lines)
	}
	// sinksOf changes the sink of each use in byteless.
	sinksOf := func(raw []byte, change func(sink map[string]any)) []byte {
		return changeReport(t, raw, func(doc map[string]any) {
			for _, v := range doc["uses"].([]any) {
				if u := v.(map[string]any); byteless[u["id"].(string)] {
					change(u["sink"].(map[string]any))
				}
			}
		})
	}
	// sameSpan gives both sinks the same byte span on one line.
	sameSpan := sinksOf(rangeless, func(sink map[string]any) {
		s := sink["span"].(map[string]any)
		s["start_line"], s["end_line"], s["start_byte"], s["end_byte"] = 6, 6, 60, 80
	})
	// noDigest keeps that span and empties the file digest of both sinks. The
	// key stays: a findings file without it is refused before any packet.
	noDigest := sinksOf(sameSpan, func(sink map[string]any) { sink["sha256"] = "" })
	for _, tc := range []struct {
		name     string
		findings []byte
		uses     int // the sinks of file that share one operation
	}{
		{"without bytes", rangeless, 0},
		{"one byte span", sameSpan, 2},
		{"one byte span without a digest", noDigest, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := loadTestCapture(t, tc.findings)
			x := newPacketIndex(c, nil, nil)
			var items []Item
			for _, item := range c.items {
				if c.index.uses[item.UseID].Sink.Span.File == file && c.index.uses[item.UseID].Configuration != nil {
					items = append(items, item)
				}
			}
			if len(items) != 3 {
				t.Fatalf("%d settings in %s, want 3", len(items), file)
			}
			shared := 0
			for _, item := range items {
				peers, omitted := x.sameOperation(item, c.index.uses[item.UseID])
				if omitted != 0 || len(peers) > 1 {
					t.Errorf("%s: same_operation %+v, %d omitted", item.WorkID, peers, omitted)
				}
				shared += len(peers)
			}
			if shared != tc.uses {
				t.Errorf("v1: %d settings name another at their operation, want %d", shared, tc.uses)
			}
			doc := savedV2Of(t, tc.findings, nil)
			sites := doc["sites"].([]any)
			at := map[string]bool{}
			for _, item := range items {
				at[item.WorkID] = true
			}
			shared = 0
			for _, v := range doc["packets"].([]any) {
				p := v.(map[string]any)
				if !at[p["work_id"].(string)] || p["site"] == nil {
					continue
				}
				shared++
				site := sites[int(p["site"].(float64))].(map[string]any)
				if site["members_total"].(float64) != 2 || len(site["members"].([]any)) != 2 {
					t.Errorf("%s: site %v", p["work_id"], site)
				}
			}
			if shared != tc.uses {
				t.Errorf("v2: %d settings have a site, want %d", shared, tc.uses)
			}
		})
	}
}
