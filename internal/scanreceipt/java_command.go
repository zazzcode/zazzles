package scanreceipt

import (
	"path"
	"strconv"
	"strings"
)

// Both readers validate the same source, operation and API association,
// including standalone reports without a manifest.
const (
	JavaRuntimeVector  = "java-runtime-vector-v1"
	JavaRuntimeLibrary = "java.lang.Runtime"
)

// CommandBinding checks Java-specific provenance. Other bindings retain
// their existing validation rules.
func CommandBinding(file, operation, contract, api, library string) bool {
	java := strings.EqualFold(path.Ext(file), ".java")
	if !java {
		return contract != JavaRuntimeVector && api != JavaRuntimeVector && library != JavaRuntimeLibrary
	}
	return operation == "Runtime.exec" && contract == JavaRuntimeVector && api == JavaRuntimeVector && library == JavaRuntimeLibrary
}

// CommandPosition is a saved vector element. It can name one input or
// one fixed string, including a literal supplied by a helper's caller.
type CommandPosition struct {
	Slot                  string
	Dependencies, Context []int
	Constant              string
	Dynamic               bool
}

// CommandLink describes a path and the corresponding input's last step.
type CommandLink struct {
	Dependency        int
	Operand, SinkSlot string
	Transfer          Site
}

// JavaCommandVector reads both native representations in source order.
// A context can contain earlier calls between two adjacent positions.
type JavaCommandVector struct {
	Sink                                    Site
	ShellCommand                            bool
	Context, Positions, Paths, Dependencies int
	Evidence                                func(int) (Site, string)
	Position                                func(int) CommandPosition
	Link                                    func(int) CommandLink
}

// Valid joins each ordered position to its own excerpts and dynamic path.
func (v JavaCommandVector) Valid() bool {
	if v.Dependencies == 0 || v.Paths != v.Dependencies || v.Paths > v.Positions || v.Positions > 16 || (v.ShellCommand && v.Positions < 3) {
		return false
	}
	var helper Site
	pos, dep, end := 0, 0, v.Sink.Start
	for i := 0; i < v.Context; i++ {
		site, text := v.Evidence(i)
		if site.Kind == "helper_call" {
			helper = site
		}
		if site.Kind == "argument" {
			return false
		}
		if site.Kind != "command_operand" {
			continue
		}
		if pos >= v.Positions || !v.Sink.contains(site) || site.Start < end {
			return false
		}
		op := v.Position(pos)
		if v.slot(pos) != op.Slot || len(op.Context) == 0 || op.Context[0] != i {
			return false
		}
		if op.Dynamic {
			if strings.HasPrefix(text, `"`) || dep >= v.Paths || len(op.Context) != 1 || op.Constant != "" || len(op.Dependencies) != 1 || op.Dependencies[0] != dep {
				return false
			}
			link := v.Link(dep)
			if link.Dependency != dep || link.Operand != op.Slot || link.SinkSlot != op.Slot || link.Transfer != site {
				return false
			}
			dep++
		} else {
			if len(op.Dependencies) != 0 {
				return false
			}
			if !strings.HasPrefix(text, `"`) {
				if len(op.Context) != 2 || op.Context[1] != i+1 || i+1 >= v.Context {
					return false
				}
				i++
				actual, value := v.Evidence(i)
				if actual.Kind != "argument" || !helper.contains(actual) {
					return false
				}
				text = value
			} else if len(op.Context) != 1 {
				return false
			}
			if len(text) < 2 || text[0] != '"' || text[len(text)-1] != '"' || text[1:len(text)-1] != op.Constant {
				return false
			}
		}
		pos++
		end = site.End
	}
	return pos == v.Positions && dep == v.Dependencies
}

func (v JavaCommandVector) slot(position int) string {
	if position == 0 {
		return "executable"
	}
	if position == 2 && v.ShellCommand {
		return "shell_command"
	}
	return "argument:" + strconv.Itoa(position)
}
