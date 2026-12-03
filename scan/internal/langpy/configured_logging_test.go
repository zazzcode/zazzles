package langpy

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestConfiguredSecretLogging(t *testing.T) {
	for _, tc := range []struct{ name, body, slot, role string }{
		{"destination after logger", "target = os.environ['CHANNEL']\n    logging.error(f'Dispatch to {target}')\n    requests.post(url=target)", analysis.ConfiguredContent, analysis.ConfiguredDestination},
		{"hostname only", "target = os.getenv('CHANNEL')\n    requests.get(target)\n    logging.info(urlparse(target).hostname)", analysis.ConfiguredURLMetadata, analysis.ConfiguredDestination},
		{"header", "x = os.environ.get('INTEGRATION')\n    requests.get('https://api.example', headers={'Authorization': 'Bearer '+x})\n    logging.error('failed %s', x)", analysis.ConfiguredContent, analysis.ConfiguredAuthorization},
		{"unrelated body", "x = os.getenv('THING')\n    requests.post('https://api.example', data=x)\n    logging.error(x)", "", ""},
		{"shadowed source", "os = type('Other', (), {'getenv': lambda _: 'constant'})\n    x = os.getenv('THING')\n    requests.get(x)\n    logging.error(x)", "", ""},
		{"different acquisition", "requests.get(os.getenv('CHANNEL'))\n    logging.info(os.getenv('CHANNEL'))", "", ""},
		{"opposing branches", "x = os.getenv('CHANNEL')\n    if request.args.get('flag'):\n        requests.get(x)\n    else:\n        logging.info(x)", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := pythonFixture(t, map[string]string{"app.py": `from flask import Flask, request
from urllib.parse import urlparse
import os
import requests
import logging
app = Flask(__name__)
@app.get('/events')
def dispatch():
    ` + tc.body + "\n    return 'ok'\n"})
			report, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			slots := map[string]bool{}
			for _, u := range report.Uses {
				if analysis.ConfiguredLog(u) {
					for _, d := range u.Dependencies {
						slots[d.SinkSlot] = true
					}
				}
			}
			if tc.slot == "" && len(slots) != 0 || tc.slot != "" && (!slots[tc.slot] || !slots[tc.role]) {
				t.Fatalf("slots=%v, expected %q and %q", slots, tc.slot, tc.role)
			}
		})
	}
}
