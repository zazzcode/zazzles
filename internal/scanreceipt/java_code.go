package scanreceipt

// Code identifies the particular operation and its single source argument.
// Readers project their native facts without interpreting the references.
type Code struct {
	Sink, Source, Transfer                               Site
	Kind, Operation, ExecutionContext, Shape, Constraint string
	Contract, API, Library                               string
	Paths, Dependencies, Dependency, Controls            int
	Operand, SinkSlot, Protection                        string
}

const scriptEngine = "java-script-engine-v1"
const templateCompiler = "java-handlebars-inline-v1"
const templateLibrary = "com.github.jknack.handlebars.Handlebars"
const scriptLibrary = "javax.script.ScriptEngine"

// CheckCode joins the operand to its last transfer and the receiver to
// its declared field. A matching path count does not prove these links.
func CheckCode[E any](c Code, context []E, roles map[string][]E, site func(E) Site) string {
	if !c.Sink.java() {
		if c.Contract == scriptEngine || c.API == scriptEngine || c.Library == scriptLibrary || c.Contract == templateCompiler || c.API == templateCompiler || c.Library == templateLibrary {
			return "Java code contract requires a Java source"
		}
		return ""
	}
	if c.Shape != "whole_program" || c.Constraint != "" || c.API != c.Contract || !c.validOperation() {
		return "Java code operation, context and API disagree"
	}
	if c.Paths != 1 || c.Dependencies != 1 || c.Dependency != 0 || c.Operand != "code" || c.SinkSlot != c.Operand || c.Controls != 0 || c.Protection != "raw" && c.Protection != "unknown" {
		return "invalid Java code source path"
	}
	if !fieldEvidence(c.Sink, c.Source, c.Transfer, "code_operand", context, roles, site) {
		return "Java code citations disagree with the bound input, receiver or operand"
	}
	return ""
}

func fieldEvidence[E any](sink, source, transfer Site, role string, context []E, roles map[string][]E, site func(E) Site) bool {
	input, operand, binding := roles["input_source"], roles[role], roles["sink_binding"]
	if len(input) != 1 || source.Kind != "input_source" || site(input[0]) != source ||
		len(operand) != 1 || transfer.Kind != role || site(operand[0]) != transfer || !sink.contains(transfer) {
		return false
	}
	handler := roles["invoked_callable"]
	if len(handler) != 1 || site(handler[0]).Kind != "invoked_callable" || !site(handler[0]).contains(source) {
		return false
	}
	return fieldBinding(sink, transfer, context, binding, site)
}

// An operation must use its own declared receiver, before its operand.
func fieldBinding[E any](sink, transfer Site, context, binding []E, site func(E) Site) bool {
	if len(binding) < 2 || len(binding) > 3 || len(context) < len(binding) {
		return false
	}
	for i, row := range binding {
		e := site(row)
		if e != site(context[i]) || e.File != sink.File || e.Digest != sink.Digest {
			return false
		}
	}
	receiver := site(binding[0])
	return receiver.Kind == "sink_binding" && sink.contains(receiver) && receiver.End <= transfer.Start &&
		site(binding[1]).Kind == "java_field" && (len(binding) == 2 || site(binding[2]).Kind == "java_import")
}

func (c Code) validOperation() bool {
	switch c.Contract {
	case scriptEngine:
		return c.Library == scriptLibrary && c.Kind == "code_execution_candidate" && c.Operation == "ScriptEngine.eval" && c.ExecutionContext == "server"
	case templateCompiler:
		return c.Library == templateLibrary && c.Kind == "template_injection_candidate" && c.Operation == "Handlebars.compileInline" && c.ExecutionContext == "template_engine"
	}
	return false
}
