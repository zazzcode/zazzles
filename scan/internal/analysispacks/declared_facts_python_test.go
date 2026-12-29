package analysispacks

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// subprocessPositions asks Python where each function of subprocess that is named takes
// "executable" and "shell" by position, counted from 0 at the command, with 0 for an option
// that cannot be given so. Popen is asked for its signature. Every other function is called
// with as many values as Popen takes while Popen is replaced by a recorder, so no process
// starts: the values that reach Popen at their own positions are Popen's. check_output hands
// its values on as the others do and adds stdout by keyword, so the real Popen raises
// TypeError from its fifth value on: its "shell" position is where the value would stand.
const subprocessPositions = `
import inspect, json, subprocess, sys
real = subprocess.Popen
names = [p.name for p in inspect.signature(real.__init__).parameters.values() if p.kind == p.POSITIONAL_OR_KEYWORD][1:]
class Reached(Exception):
    pass
def recorder(*values, **options):
    raise Reached(values)
subprocess.Popen = recorder
marks = tuple(range(len(names)))
calls = {}
for name in sys.argv[1:]:
    got = marks
    if name != "Popen":
        try:
            getattr(subprocess, name)(*marks)
            got = ()
        except Reached as reached:
            got = reached.args[0]
        except TypeError:
            got = ()
    calls[name] = {o: names.index(o) if got[:names.index(o) + 1] == marks[:names.index(o) + 1] else 0 for o in ("executable", "shell")}
print(json.dumps({"version": sys.version.split()[0], "calls": calls}))
`

// TestPythonSubprocessPositionsMatchPython compares ExecutableAt and ShellAt of every row
// of the module subprocess with the Python that is installed. It checks these two fields
// and no other, so it makes no row checked. Without a python3 that runs it is skipped, and
// the skip says why: run it with -v to see that it was not skipped.
func TestPythonSubprocessPositionsMatchPython(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not installed")
	}
	var functions []string
	for _, name := range PythonCommandCalls.Names() {
		if function, ok := strings.CutPrefix(name, "subprocess."); ok {
			functions = append(functions, function)
		}
	}
	command := exec.Command(python, append([]string{"-I", "-c", subprocessPositions}, functions...)...)
	var problem strings.Builder
	command.Stderr = &problem
	raw, err := command.Output()
	if err != nil {
		t.Skipf("%s did not run: %v\n%s", python, err, problem.String())
	}
	var answer struct {
		Version string
		Calls   map[string]map[string]int
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		t.Fatal(err)
	}
	t.Logf("Python %s, %d functions", answer.Version, len(functions))
	for _, function := range functions {
		row, _ := PythonCommandCalls.Get("subprocess." + function)
		if at := answer.Calls[function]; row.ExecutableAt != at["executable"] || row.ShellAt != at["shell"] {
			t.Errorf("subprocess.%s: the row has executable at %d and shell at %d, Python %s has them at %d and %d", function, row.ExecutableAt, row.ShellAt, answer.Version, at["executable"], at["shell"])
		}
	}
}
