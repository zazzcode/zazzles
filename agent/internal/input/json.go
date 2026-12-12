// Package input checks ambiguity at JSON trust boundaries.
package input

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Unique rejects case aliases and duplicate keys before typed decoding.
func Unique(d *json.Decoder, depth int) error {
	if depth > 80 {
		return errors.New("request too deeply nested")
	}
	tok, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	for d.More() {
		if delim == '{' {
			k, err := d.Token()
			if err != nil {
				return err
			}
			name := strings.ToLower(k.(string))
			if seen[name] {
				return fmt.Errorf("duplicate key %q", name)
			}
			seen[name] = true
		}
		if err := Unique(d, depth+1); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}
