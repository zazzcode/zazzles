package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/lang"

// PythonArguments says how a process call of Python takes the program and its arguments.
type PythonArguments int

const (
	// PythonArgumentsFirst: the first argument is the command text or the whole argument list.
	PythonArgumentsFirst PythonArguments = iota
	// PythonArgumentsEach: the program, then each argument, as create_subprocess_exec(program, *args).
	PythonArgumentsEach
	// PythonArgumentsNamedEach: the program, the name that the program sees as its own, then
	// each argument, as os.execl(path, arg0, *args).
	PythonArgumentsNamedEach
	// PythonArgumentsNamedList: the program, then one list that starts with the name that
	// the program sees as its own, as os.execv(path, argv).
	PythonArgumentsNamedList
)

// PythonCommandCall is what the Python reader holds for a process call.
type PythonCommandCall struct {
	Contract string // the operation contract
	Shell    bool   // the first argument is always the text of a shell command
	// Param: the keyword name of the command text, the argument list or the program. It is
	// read only when the call has no positional argument.
	Param string
	Args  PythonArguments
	// ModeFirst: a mode stands before the program, as in os.spawnl(mode, file, ...). It is
	// read only with the two layouts that hold a name.
	ModeFirst bool
	// EnvLast: the last of the arguments given one by one is the environment, as in
	// os.execle(path, arg0, ..., env). It is read only with PythonArgumentsNamedEach. With
	// PythonArgumentsNamedList the reader takes nothing after the list, so os.execve(path,
	// argv, env) and its like leave it false although they take an environment too.
	EnvLast bool
	// ExecutableAt and ShellAt are the positions at which the call also takes its options
	// "executable" and "shell" without a keyword, counted from 0 at the command. A row sets
	// both or neither: the reader asks ShellAt whether there are any. Without them the call
	// takes the options only by keyword. subprocess.run, call, check_call and check_output
	// hand their positional arguments to Popen unchanged, so their positions are Popen's.
	ExecutableAt, ShellAt int
	// Summarized: a helper function that makes this call can be summarized (nativeCall).
	Summarized bool
}

// PythonCommandCalls are the process calls of Python by their qualified name.
var PythonCommandCalls = declare(lang.Python, TagCommand, map[string]PythonCommandCall{
	"os.system":               {Contract: PythonOSContract, Shell: true, Param: "command", Summarized: true},
	"os.popen":                {Contract: PythonOSContract, Shell: true, Param: "cmd", Summarized: true},
	"subprocess.run":          {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
	"subprocess.Popen":        {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
	"subprocess.call":         {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
	"subprocess.check_call":   {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},
	"subprocess.check_output": {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 8, Summarized: true},

	"subprocess.getoutput":            {Contract: PythonProcessContract, Shell: true, Param: "cmd", Summarized: true},
	"subprocess.getstatusoutput":      {Contract: PythonProcessContract, Shell: true, Param: "cmd", Summarized: true},
	"asyncio.create_subprocess_shell": {Contract: PythonProcessContract, Shell: true, Param: "cmd"},
	"asyncio.create_subprocess_exec":  {Contract: PythonProcessContract, Param: "program", Args: PythonArgumentsEach},
	"pty.spawn":                       {Contract: PythonProcessContract, Param: "argv"},
	"os.execl":                        {Contract: PythonProcessContract, Param: "path", Args: PythonArgumentsNamedEach, Summarized: true},
	"os.execle":                       {Contract: PythonProcessContract, Param: "path", Args: PythonArgumentsNamedEach, EnvLast: true, Summarized: true},
	"os.execlp":                       {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, Summarized: true},
	"os.execlpe":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, EnvLast: true},
	"os.execv":                        {Contract: PythonProcessContract, Param: "path", Args: PythonArgumentsNamedList, Summarized: true},
	"os.execve":                       {Contract: PythonProcessContract, Param: "path", Args: PythonArgumentsNamedList, Summarized: true},
	"os.execvp":                       {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, Summarized: true},
	"os.execvpe":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, Summarized: true},
	"os.spawnl":                       {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, ModeFirst: true},
	"os.spawnle":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, ModeFirst: true, EnvLast: true},
	"os.spawnlp":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, ModeFirst: true},
	"os.spawnlpe":                     {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedEach, ModeFirst: true, EnvLast: true},
	"os.spawnv":                       {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, ModeFirst: true},
	"os.spawnve":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, ModeFirst: true},
	"os.spawnvp":                      {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, ModeFirst: true},
	"os.spawnvpe":                     {Contract: PythonProcessContract, Param: "file", Args: PythonArgumentsNamedList, ModeFirst: true},
})
