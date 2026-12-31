package analysispacks

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// Select resolves scanner interpretation from existing verified source facts.
// It does not infer a library from a package declaration, name, or source text.
// Candidate kinds without a registered family keep their existing runtime
// paths and are rejected here rather than trusted to generic judgment.
func Select(use analysis.CandidateUse) (*analysis.ComponentSelection, error) {
	if err := Validate(); err != nil {
		return nil, err
	}
	return embedded.selectUse(use)
}

// anyLanguage reports a contract that belongs to no language, driver or package, so the
// checks of the language do not apply.
func anyLanguage(id string) bool {
	return id == SQLTextContract || id == PackageHTTPClientContract || id == NamedRedirectContract || id == NamedHTMLContract || id == PageCallContract
}

func (c *catalog) selectUse(use analysis.CandidateUse) (*analysis.ComponentSelection, error) {
	family := FamFamily(use.Kind)
	if family == nil {
		return nil, fmt.Errorf("component selection is not registered for candidate kind %q", use.Kind)
	}
	language, ok := sourceLanguage(use, family)
	if !ok || !family.supports(language) {
		return nil, fmt.Errorf("unsupported %s source language", family.Label)
	}
	if family.Name != "xss" && family.Name != "logging" && family.Name != "pollution" && family.Name != accountFamilyName && !family.ObservationOnly && !family.RequiresAPI && use.APIModel != nil {
		return nil, fmt.Errorf("%s selection must not carry an API contract", family.Label)
	}
	var contract *analysis.APIModel
	if family.RequiresAPI || (family.Name == "pollution" || family.Name == accountFamilyName) && use.APIModel != nil {
		if use.APIModel == nil || use.Completeness == nil || len(use.Completeness.Evidence["sink_binding"]) == 0 {
			return nil, fmt.Errorf("%s component selection needs verified API binding", family.Label)
		}
		contract = familyContract(family, use.APIModel.ID)
		if contract == nil || !reflect.DeepEqual(contract, use.APIModel) {
			return nil, fmt.Errorf("unsupported or conflicting verified %s API contract", family.Label)
		}
		if family.Name == "sql" && language == lang.Java && contract.ID != SQLTextContract {
			return nil, fmt.Errorf("Java supports only statement text")
		}
		if family.Name == "deserialization" {
			javaSource := language == lang.Java
			javaFacts := use.Deserialization != nil && use.Deserialization.ContractID == JavaDeserializationContract
			if javaSource != (contract.ID == JavaDeserializationContract) || javaSource != javaFacts || javaSource && !validJavaDeserialization(use) {
				return nil, fmt.Errorf("Java decoder contract, data or configuration mismatch")
			}
		}
		if family.Name == "code" {
			if (language == lang.Java) != javaCodeContract(contract.ID) {
				return nil, fmt.Errorf("code contract %q and Java source language disagree", contract.ID)
			}
			if language == lang.Java {
				if !validJavaCode(use, contract.ID) {
					return nil, fmt.Errorf("Java code facts disagree with contract %q", contract.ID)
				}
			}
		}
		if family.Name == "redirect" && (language == lang.Java) != (contract.ID == JavaRedirectContract) {
			return nil, fmt.Errorf("redirect contract and Java source language disagree")
		}
		if family.Name == "command" && (language == lang.Java) != (contract.ID == JavaRuntimeContract) {
			return nil, fmt.Errorf("command contract and Java source language disagree")
		}
		if family.Name == "path" && (language == lang.Java) != (contract.ID == JavaReadStringContract) {
			return nil, fmt.Errorf("path contract and Java source language disagree")
		}
		if operandFamily(family.Name) && !anyLanguage(contract.ID) && (language == lang.Python) != strings.HasPrefix(contract.ID, "python-") {
			return nil, fmt.Errorf("language and interpreter/redirect API conflict")
		}
		phpContract := strings.HasPrefix(contract.ID, "php-") || contract.ID == SymfonyProcessContract ||
			contract.ID == SymfonyFileResponseContract || contract.ID == SymfonyHTTPClientContract ||
			contract.ID == SymfonyUploadedFileMove || contract.ID == SymfonyRedirectContract
		if family.RequiresAPI && language == lang.PHP && !phpContract && !anyLanguage(contract.ID) {
			return nil, fmt.Errorf("PHP %s candidate requires a php- contract", family.Label)
		}
		if family.RequiresAPI && language != lang.PHP && phpContract {
			return nil, fmt.Errorf("php contract selected for non-PHP %s candidate", family.Label)
		}
		if family.Name == "sql" && !anyLanguage(contract.ID) && language != lang.PHP && (language == lang.Python) == JavaScriptSQLLibrary(contract.Library) {
			return nil, fmt.Errorf("%s language and API capability conflict", family.Label)
		}
	}
	entry := ""
	if entries := family.entryIDs(); len(entries) > 0 {
		entry = use.EntryKind
		if use.EntryFacts != nil {
			if entry != "" && entry != use.EntryFacts.Kind {
				return nil, fmt.Errorf("conflicting entry applicability")
			}
			entry = use.EntryFacts.Kind
		}
		if !contains(entries, "entry."+entry) {
			return nil, fmt.Errorf("unsupported %s entry capability %q", family.Label, entry)
		}
		// The Java reader has no standalone function dispatch.
		if language == lang.Java && entry != "http" {
			return nil, fmt.Errorf("unsupported Java %s entry capability %q", family.Label, entry)
		}
		if family.PythonHTTPOnly && language == lang.Python && entry != "http" && entry != analysis.FunctionEntryKind {
			return nil, fmt.Errorf("unsupported Python %s entry capability", family.Label)
		}
		if family.PHPHTTPOnly && language == lang.PHP && entry != "http" && entry != analysis.FunctionEntryKind {
			return nil, fmt.Errorf("unsupported PHP %s entry capability", family.Label)
		}
	}
	roots := []string{family.Pack, languageID(family, language)}
	if entry != "" {
		if family.Name == "pollution" {
			roots = append(roots, "entry.pollution."+entry)
		} else if entry == "browser" && operandFamily(family.Name) {
			roots = append(roots, "entry."+family.Name+".browser")
		} else {
			roots = append(roots, "entry."+entry)
		}
	}
	if contract != nil {
		roots = append(roots, "api."+contract.ID)
	}
	if family.ObservationOnly {
		extra, err := outboundRoots(use, language)
		if err != nil {
			return nil, err
		}
		roots = append(roots, extra...)
		if use.APIModel != nil {
			contract = use.APIModel
		}
	}
	if family.Name == "xss" {
		extra, err := xssRoots(use)
		if err != nil {
			return nil, err
		}
		roots = append(roots, extra...)
	}
	if use.InputFacts != nil {
		if language == lang.Java {
			return nil, fmt.Errorf("Java inputs are bound by the HTTP invocation")
		}
		if use.InputFacts.Validate(use.Dependencies) != nil || (use.EntryFacts != nil && (use.EntryFacts.Kind != use.InputFacts.Acquisition || use.EntryFacts.Location.Span != use.InputFacts.Binding.Span || use.EntryFacts.Location.SHA256 != use.InputFacts.Binding.SHA256)) {
			return nil, fmt.Errorf("invalid input facts")
		}
		input := "source.node-input-v2"
		switch family.Name {
		case "code", "redirect", "upload", "pollution", "deserialization":
			input = "source.node-input-" + family.Name + "-v1"
		case "path":
			input = "source.node-input-path-v2"
		case "ssrf":
			input = "source.node-input-ssrf-v2"
		}
		if language == lang.Python {
			if use.InputFacts.Acquisition != "http" || use.EntryFacts == nil || use.EntryFacts.HTTP == nil || use.InputFacts.Framework != use.EntryFacts.HTTP.Framework {
				return nil, fmt.Errorf("invalid Python HTTP input binding")
			}
			input = "source.python-input-v1"
			if operandFamily(family.Name) {
				input = "source.python-input-" + family.Name + "-v1"
			}
		}
		if language == lang.PHP {
			if use.InputFacts.Acquisition != "http" || use.EntryFacts == nil || use.EntryFacts.HTTP == nil {
				return nil, fmt.Errorf("invalid PHP HTTP input binding")
			}
			switch use.InputFacts.Framework {
			case "php", "unknown": // a route that is known by its form only
				input = "source.php-input-v1"
				if family.Name == "upload" || family.Name == "deserialization" || family.Name == "ssrf" || family.Name == "logging" {
					input = "source.php-input-" + family.Name + "-v1"
				}
				if use.Kind == TemplateKind {
					input = "source.php-input-template-v1"
				}
				if applicationFamily(family.Name) {
					input = "source.php-input-" + family.Name + "-v1"
				}
			case "symfony":
				if use.EntryFacts.HTTP.Framework != "symfony" {
					return nil, fmt.Errorf("invalid Symfony HTTP input binding")
				}
				input = "source.symfony-input-v1"
				if applicationFamily(family.Name) {
					input = "source.symfony-input-" + family.Name + "-v1"
				}
			default:
				return nil, fmt.Errorf("invalid PHP HTTP input binding")
			}
		}
		roots = append(roots, input)
	}
	ids, err := c.closure(roots)
	if err != nil {
		return nil, err
	}
	protocol := familyProtocol(family.Name)
	s := &analysis.ComponentSelection{Pack: c.familyRef(family.Pack, protocol), Components: []analysis.ComponentRef{}, Required: []string{}, Limits: []string{}}
	roles := map[string]bool{}
	if use.Completeness != nil {
		for _, role := range use.Completeness.Required {
			roles[role] = true
		}
	}
	limits := map[string]bool{}
	for _, id := range ids {
		v := c.components[id]
		expected := use.Kind
		switch v.Kind {
		case "language_guidance":
			expected = string(language)
		case "compiled_capability":
			if strings.HasPrefix(v.ID, "entry.") {
				expected = entry
			}
		case "api_contract":
			expected = contract.Library
		}
		applicable := false
		for _, a := range v.Applicability {
			if a == expected {
				applicable = true
			}
		}
		if !applicable {
			return nil, fmt.Errorf("component applicability conflict: %s", id)
		}
		s.Components = append(s.Components, c.familyRef(id, protocol))
		for _, role := range v.Required {
			roles[role] = true
		}
		for _, limit := range v.Limits {
			limits[limit] = true
		}
	}
	for role := range roles {
		s.Required = append(s.Required, role)
	}
	sort.Strings(s.Required)
	for limit := range limits {
		s.Limits = append(s.Limits, limit)
	}
	sort.Strings(s.Limits)
	s.Digest = digest(s)
	return s, nil
}

func contains(items []string, want string) bool {
	for _, v := range items {
		if v == want {
			return true
		}
	}
	return false
}

// Attach records offline selection or explicit coverage failure without altering
// the original source facts, claim blockers, or discovery identities.
func Attach(use *analysis.CandidateUse) {
	if FamFamily(use.Kind) == nil {
		return
	}
	selection, err := Select(*use)
	if err != nil {
		use.Components = &analysis.ComponentSelection{Failure: err.Error()}
		return
	}
	use.Components = selection
}
