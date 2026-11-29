package enrich

import (
	"encoding/json"
	"math"
	"strconv"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type epssResponse struct {
	Status string `json:"status"`
	Code   int    `json:"status-code"`
	Data   []struct {
		CVE        string `json:"cve"`
		Score      string `json:"epss"`
		Percentile string `json:"percentile"`
		Date       string `json:"date"`
	} `json:"data"`
}

func readEPSS(r response) (map[string]model.EPSSScore, lookupStatus) {
	if status := responseStatus(r); status.state != fetched {
		return nil, status
	}
	var data epssResponse
	if json.Unmarshal(r.body, &data) != nil || data.Status != "OK" || data.Code != 200 || data.Data == nil {
		return nil, invalidResponse
	}
	result := make(map[string]model.EPSSScore, len(data.Data))
	for _, v := range data.Data {
		score, scoreValid := probability(v.Score)
		percentile, percentileValid := probability(v.Percentile)
		if !cvePattern.MatchString(v.CVE) || !scoreValid || !percentileValid || !validDate(v.Date) || result[v.CVE].CVE != "" {
			return nil, invalidResponse
		}
		result[v.CVE] = model.EPSSScore{CVE: v.CVE, Score: score, Percentile: percentile, Date: v.Date}
	}
	return result, success
}

func probability(s string) (float64, bool) {
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil && !math.IsNaN(f) && f >= 0 && f <= 1
}
