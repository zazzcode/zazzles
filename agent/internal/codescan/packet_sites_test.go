package codescan

import (
	"testing"
)

// TestPacketSitesNeedAnOperation holds that a sink span without bytes is no
// operation, as the scanner's OperationOf says: two settings without a range
// in one file (lines 6 and 10) share no packet v2 site and are not each
// other's v1 same_operation. Given the same byte span, the same two records
// do share a site, so the check is not vacuous.
func TestPacketSitesNeedAnOperation(t *testing.T) {
	t.Parallel()
	rangeless := readTestFile(t, settingCaptureRoot, "capture-php-rangeless.json")
	const file = "config/packages/framework.yaml"
	// bytelessUses returns the use IDs of the sinks without bytes in file.
	bytelessUses := func(doc map[string]any) map[string]bool {
		uses := map[string]bool{}
		for _, v := range doc["uses"].([]any) {
			u := v.(map[string]any)
			s := u["sink"].(map[string]any)["span"].(map[string]any)
			if s["file"] == file && s["start_byte"].(float64) >= s["end_byte"].(float64) {
				uses[u["id"].(string)] = true
			}
		}
		return uses
	}
	var lines []float64
	changeReport(t, rangeless, func(doc map[string]any) {
		for _, v := range doc["uses"].([]any) {
			u := v.(map[string]any)
			if bytelessUses(doc)[u["id"].(string)] {
				lines = append(lines, u["sink"].(map[string]any)["span"].(map[string]any)["start_line"].(float64))
			}
		}
	})
	if len(lines) != 2 || lines[0] == lines[1] {
		t.Fatalf("the capture has sinks without bytes in %s at lines %v, want two lines", file, lines)
	}
	// sameSpan gives both sinks of the file the same byte span on one line.
	sameSpan := changeReport(t, rangeless, func(doc map[string]any) {
		uses := bytelessUses(doc)
		for _, v := range doc["uses"].([]any) {
			if u := v.(map[string]any); uses[u["id"].(string)] {
				s := u["sink"].(map[string]any)["span"].(map[string]any)
				s["start_line"], s["end_line"], s["start_byte"], s["end_byte"] = 6, 6, 60, 80
			}
		}
	})
	for _, tc := range []struct {
		name     string
		findings []byte
		uses     int // the sinks of file that share one operation
	}{
		{"without bytes", rangeless, 0},
		{"one byte span", sameSpan, 2},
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
