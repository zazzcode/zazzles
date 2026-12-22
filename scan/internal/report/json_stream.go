package report

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"io"
)

// WriteIndentedJSON writes v to w as json.Encoder with SetIndent("", "  ")
// writes it: the same bytes, HTML escaping and trailing newline included.
// It streams the text to w as it is encoded, where the Encoder holds the
// compact text and an indented copy of the whole value before one write.
// Use it for whole reports; on an error w may hold a prefix of the text.
func WriteIndentedJSON(w io.Writer, v any) error {
	if err := jsonv2.MarshalWrite(w, v, json.DefaultOptionsV1(), jsontext.WithIndent("  ")); err != nil {
		return err
	}
	_, err := w.Write([]byte{'\n'})
	return err
}
