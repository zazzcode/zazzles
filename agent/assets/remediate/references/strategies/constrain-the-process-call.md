# Constrain the process call

Strategy `constrain-the-process-call` · [All strategies](index.md) · [Code Scan handoff](../sources.md)

## Pattern

A value from outside the code reaches a shell command, chooses the program or its shell settings, or becomes an option
or code the program acts on. An attacker runs commands of their choice, or makes the program read, write or send what
they choose.

## Check that it is real

Start here for every item, also a confirmed one. Look hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

**Harmless input.** For shell text: `x;echo zq`, `$(echo zq)` and `x` plus a line break and `echo zq`; look for `zq`
in the output, or have the command create a marker file in a temporary directory. For an option: a value that starts
with `-` and changes what the program prints, such as `--version`. For a program choice: the name of a harmless program.

**Protections that count**, on every path before the call: no shell, a fixed program, and each value one argument that
does not start with `-` or follows an end-of-options marker that program documents; or shell text built only from text
held in code and non-negative numbers converted in code. A choice uses a fixed list. Quoting alone, removing `;`, `&`
and `|`, a type check, a length limit, a caught error, or assuming `--` ends options in every program do not.

## Repair

- Prefer no process: do the work with a library of the language the project already uses.
- Otherwise call one fixed program by absolute path with an argument list and the shell off. Keep shell settings and
  the environment constant.
- Make each outside value exactly one argument. Reject a value that starts with `-`, or place it after an end-of-options
  marker only when that program's own documentation says it supports one.
- Map a requested program, mode or option to a fixed list held in code. Pass numbers converted, never negative.
- Never pass an outside value as code to an interpreter, as a script, or to an option that runs a command.
- Keep ordinary values working: spaces, quotes and non-Latin text are harmless once each value is its own argument.
- If the weak place has more than one caller, follow the [shared-code guide](../shared-code.md) before changing it.

## Looks fixed, is not

- Removing `;`, `&` and `|`: `$(echo zq)` and a line break still start a command.
- Quoting the value for the shell: `--version`, or an option that writes a file, is still read as an option.
- An argument list with the shell still on: in some runtimes the list is joined into shell text and `x;echo zq` runs;
  in others only the first item is the command.
- Inserting a value inside quotes the code already wrote: `x' ; echo zq '` closes them.
- A pattern whose end anchor accepts a final line break: in some engines `abc` plus a line break passes `^[a-z]+$`.
  Anchor to the absolute end of the text.
- An allowed set narrower than ordinary values: a file name with a space stops working. That is a regression.

## Find the intended limit

- What callers send: forms, scripts, documentation, tests, seeds and sibling routes that call the same program.
- What the program needs: its documented arguments for this task. Values outside that set are refused.
- Which records the process touches: when the program reads or writes stored data, the reach question asks whether a
  plain value can name another user's data.
- When the sources disagree or show nothing, the disposition is `needs_owner`. Ask: "Which values may this route pass
  to the program, and which options must it never set?"

## Prove it

- Attack inputs: each shell marker, an option value and a program name. Assert that no marker appears, no marker file
  exists and the option had no effect.
- Ordinary inputs: one test per distinct ordinary value form, including spaces, quotes and non-Latin text when sent.
- Unaffected control: a sibling route that calls the same program behaves as before.
- Check each caller on its own. Turn the old construction back on once and see the attack test fail.
- **Last step.** Before you choose the disposition, reread your own notes on this item. If the
  [reach question](../sources.md#check-what-a-plain-value-reaches) is open or answered yes for any caller, or a note
  names a doubt you did not resolve, it is not `repaired`. Repair further, or set `needs_owner` with the question.

## Language notes

A repair that the protection catalog does not list can still be correct. A rescan may then still report the item, and
the behavior tests decide.

**JavaScript and TypeScript.** Usual API: `child_process`. Safe form: `execFile` or `spawn` with an argument array and
no `shell` option. The scanner records the guard and the decision model judges it (judged form
`command.js.guard-contracts`). Trap: `{ shell: true }` joins the array into shell text.

```js
const { execFile } = require('child_process');
function lookup(host, done) {
  if (typeof host !== 'string' || !/^[a-z0-9.-]+$/i.test(host) || host.startsWith('-')) return done(new Error('host'));
  execFile('/usr/bin/host', [host], done);
}
module.exports = { lookup };
```

**Python.** Usual API: `subprocess`. Safe form: `subprocess.run` with a list and the default `shell=False`; test with
`re.fullmatch`, because `$` also matches before a final line break, and `re.A`, because with `re.I` alone the Kelvin
sign matches `[a-z]`. Trap: with `shell=True`, only the first list item is the command; the others become the shell's
own arguments.

```python
import re
import subprocess
def lookup(host):
    if not isinstance(host, str) or not re.fullmatch(r"[a-z0-9.-]+", host, re.I | re.A) or host.startswith("-"):
        raise ValueError("invalid host")
    return subprocess.run(["/usr/bin/host", host], capture_output=True, text=True, timeout=10).stdout
```

**PHP.** Usual API: `exec`, `shell_exec`, `proc_open`. Safe form: `proc_open` with an array command, which since PHP 7.4
runs the program without a shell. Trap: `escapeshellarg` quotes for the shell, but `--version` stays an option.

```php
<?php
function lookup(string $host): string {
    if (!preg_match('/\A[a-z0-9.-]+\z/i', $host) || str_starts_with($host, '-')) throw new ValueError('host');
    $p = proc_open(['/usr/bin/host', $host], [1 => ['pipe', 'w']], $pipes);
    $out = stream_get_contents($pipes[1]);
    proc_close($p);
    return $out;
}
```
