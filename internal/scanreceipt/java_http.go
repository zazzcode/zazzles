package scanreceipt

import (
	"path"
	"strings"
)

// Site is the source identity needed to join a Java mapping, declaration and inputs.
type Site struct {
	File, Digest, Kind string
	Start, End         int
	// A repeated citation can also compare the source excerpt and lines.
	// Model-specific rendering never identifies the original source.
	Text                string
	FirstLine, LastLine int
}

func (s Site) java() bool { return strings.EqualFold(path.Ext(s.File), ".java") }
func (s Site) contains(inner Site) bool {
	return s.File == inner.File && s.Digest == inner.Digest && s.Start <= inner.Start && inner.Start < inner.End && inner.End <= s.End
}

// JavaCatalog enforces a single registration, concrete target and invocation
// per mapping. The two readers supply records in that order.
type JavaCatalog map[string]*javaHandler
type javaHandler struct {
	mapping, method     Site
	registered, invoked bool
	parameters          map[string]bool
	lastEnd             int
}

func (c JavaCatalog) Entry(id string, site Site, http bool) bool {
	if !site.java() {
		return !http && site.Kind != "java_http_mapping"
	}
	if !http || site.Kind != "java_http_mapping" {
		return false
	}
	c[id] = &javaHandler{mapping: site}
	return true
}

func (c JavaCatalog) Registration(id string, site Site, framework string) bool {
	h := c[id]
	if h == nil {
		return site.Kind != "java_http_mapping" && !site.java() && framework != "java-annotation"
	}
	if h.registered || h.mapping != site || framework != "java-annotation" {
		return false
	}
	h.registered = true
	return true
}

func (c JavaCatalog) Dispatch(id, mechanism, resolution, language string, def Site) bool {
	h := c[id]
	if h == nil {
		return mechanism != "java_http_handler" && language != "java" && !def.java() && def.Kind != "java_method" && def.Kind != "java_returned_lambda"
	}
	if h.method.Kind != "" || mechanism != "java_http_handler" || resolution != "resolved" || language != "java" || def.Kind != "java_method" || !def.contains(h.mapping) {
		return false
	}
	h.method = def
	return true
}

func (c JavaCatalog) Invocation(id string) bool {
	h := c[id]
	if h == nil {
		return true
	}
	if h.invoked || !h.registered || h.method.Kind == "" {
		return false
	}
	h.invoked = true
	h.lastEnd = h.mapping.End
	return true
}

func (c JavaCatalog) Input(id, parameter, role, origin string, projection []string, site Site) bool {
	h := c[id]
	if h == nil {
		return true
	}
	if parameter == "" || h.parameters[parameter] || site.Start < h.lastEnd ||
		(role != "http.query" && role != "http.header") || origin != "external" || len(projection) != 1 || projection[0] == "" ||
		site.Kind != "input_source" || !h.method.contains(site) {
		return false
	}
	if h.parameters == nil {
		h.parameters = make(map[string]bool)
	}
	h.parameters[parameter] = true
	h.lastEnd = site.End
	return true
}

func (c JavaCatalog) Complete() bool {
	for _, h := range c {
		if !h.invoked {
			return false
		}
	}
	return true
}

// Entry checks a selected registration against the inventoried file.
func (j *JavaInventory) Entry(site Site, onlyJava bool) bool {
	if !site.java() {
		return !onlyJava
	}
	pin := j.paths[site.File]
	return pin.listed && pin.digest == site.Digest && site.Kind == "java_http_mapping" && site.Start >= 0 && site.End > site.Start && int64(site.End) <= pin.size
}
