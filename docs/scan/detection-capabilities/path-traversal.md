# Path traversal coverage

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/path-traversal.md) · [CWE-22](https://cwe.mitre.org/data/definitions/22.html)

The claim concerns the effective filesystem path or archive entry name. For operations that touch two paths, the source and destination are assessed separately.
In a judged scan, select this family with `--only-family path`.

## Recorded and decidable

| Form | Example | What the scanner can establish |
| --- | --- | --- |
| Verified file and archive paths | Node `fs.readFile` or `fs.rename`, Python `open` or `shutil.move`, plain-PHP filesystem APIs | Assess the request-derived path at the verified operand under the declared POSIX assumptions |
| Java file read | `Files.readString(Path.of(file))` | Follow a named HTTP query or header string to the read, directly or through one same-class helper. Creating a path provides no containment check. |
| Archive extraction paths | A verified `adm-zip` extraction, `unzipper` entry write, or Python `TarFile.extractall` | Follow the archive or entry path and record supported extractor controls |
| Contained paths | A resolved value is checked against a trusted directory at a component boundary | May be Protected when every relevant path is contained |
| Single-component file responses | A checked filename is shortened by a verified helper and resolved under a fixed POSIX base | Carries the separator constraint through the helper into the file-only response claim |
| Weak containment tests | A raw prefix check does not enforce a path separator boundary | Can support a construction-practice finding |
| Symfony file responses | A controller `file()` call or `BinaryFileResponse` reads argument 0 | Trace the request or stored path to the verified read |
| PHP file call known by its name | `response()->download($path)`, `File::put($path, $data)`, `new LazyOpenStream($path, 'r')` of any package | The role comes from the name (`php-named-file-v1`), and the model is asked whether the call uses a file in the file system at that path. Can be a Confirmed vulnerability or Not applicable, never Protected (`operation_from_name`). A cache is no file, and a name given to the browser for a download (`$pdf->download($name)`) needs a directory in the text |

## Recorded in Review

| ID | Form | Example | Why it is in Review | Evidence needed |
| --- | --- | --- | --- | --- |
| `PATH-R01` | Tar filter depends on runtime defaults | `extractall` omits `filter`, or the filter is dynamic | Review with `tar_filter_unresolved` | Establish the Python runtime and the effective filter |
| `PATH-R02` | Unresolved effective path | An unmodeled helper or middleware transforms the final filesystem operand | Review when containment on the same operand is unresolved | Follow the transformation and its enforcing controls |
| `PATH-R03` | Unresolved Symfony file operand | A configured or stored response path has no witnessed origin | Review while path construction is unresolved | Identify the directory and path writer |

## Not recorded

| ID | Form | Example | Boundary or evidence needed |
| --- | --- | --- | --- |
| `PATH-N01` | Unverified serving wrapper | `express.static` or a project-specific filesystem wrapper | Model the effective filesystem operation and its root semantics |
| `PATH-N02` | Runtime filesystem behavior | A path traverses symlinks or relies on race-dependent state | Establish runtime filesystem behavior and deployment conditions |
| `PATH-N03` | Windows path semantics | A Windows drive or UNC path reaches an otherwise supported file API | Add platform-specific path and containment rules |
| `PATH-N04` | Other Java file operations | A read with a charset argument or a write | Verify the operation and the roles of its arguments before tracing a path. |
