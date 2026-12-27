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
		return mechanism != methodHandler && mechanism != classHandler && language != "java" && !def.java() && def.Kind != "java_method" && def.Kind != "java_returned_lambda"
	}
	if h.method.Kind != "" || !h.reaches(mechanism, def) || resolution != "resolved" || language != "java" || def.Kind != "java_method" {
		return false
	}
	h.method = def
	return true
}

// A mapping stands on its method, or on the class before the method.
const (
	methodHandler = "java_http_handler"
	classHandler  = "java_class_handler"
)

func (h *javaHandler) reaches(mechanism string, def Site) bool {
	switch mechanism {
	case methodHandler:
		return def.contains(h.mapping)
	case classHandler:
		return def.File == h.mapping.File && def.Digest == h.mapping.Digest && h.mapping.End <= def.Start
	}
	return false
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
	h.lastEnd = max(h.mapping.End, h.method.Start)
	return true
}

func (c JavaCatalog) Input(id, parameter, role, origin string, projection []string, site Site) bool {
	h := c[id]
	if h == nil {
		return true
	}
	if parameter == "" || h.parameters[parameter] || site.Start < h.lastEnd ||
		!javaInput(role, projection) || origin != "external" ||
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

// A query or header input names its field. The request object has none.
func javaInput(role string, projection []string) bool {
	switch role {
	case "http.query", "http.header":
		return len(projection) == 1 && projection[0] != ""
	case "http.request":
		return len(projection) == 0
	}
	return false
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
