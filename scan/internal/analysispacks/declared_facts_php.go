package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/lang"

// PHPShellExec is also the operation saved for a PHP backtick expression.
const PHPShellExec = "shell_exec"

// PHPCommandCall describes a function that takes shell text. Only some of
// those calls also occur in the reader's unary helper summaries.
type PHPCommandCall struct {
	Witness bool
}

// PHPCommandCalls lists process functions by their bare PHP names.
var PHPCommandCalls = declare(lang.PHP, TagCommand, map[string]PHPCommandCall{
	"system":     {Witness: true},
	"exec":       {Witness: true},
	PHPShellExec: {Witness: true},
	"passthru":   {Witness: true},
	"popen":      {},
	"proc_open":  {},
})

// PHPOutputTransform describes the first argument of an output call. All
// these functions also occur in unary helper summaries and the Twig text set.
// Protection and Evidence are the reader's existing saved words.
type PHPOutputTransform struct {
	Protection, Evidence string
	Flags                bool // record the second argument, even when absent
	Transfer             bool // also append the evidence to the path's transfers
}

// PHPOutputTransforms lists encoders and sanitizers by their bare PHP names.
var PHPOutputTransforms = declare(lang.PHP, TagXSS, map[string]PHPOutputTransform{
	"htmlspecialchars": {Protection: "encoded", Evidence: "escape_transform", Flags: true},
	"htmlentities":     {Protection: "encoded", Evidence: "escape_transform", Flags: true},
	"urlencode":        {Protection: "url_encoded", Evidence: "url_encode_transform", Transfer: true},
	"rawurlencode":     {Protection: "url_encoded", Evidence: "url_encode_transform", Transfer: true},
	"strip_tags":       {Protection: "sanitized", Evidence: "sanitize_transform"},
})

const (
	phpEscapeArg     = "escapeshellarg"
	phpEscapeCommand = "escapeshellcmd"
	// PHPShellQuoteReason is the existing reason shared by both calls.
	PHPShellQuoteReason = phpEscapeArg + "/" + phpEscapeCommand + " quotes the shell operand"
)

// PHPShellQuote describes a shell quoting call on the first argument.
// Both calls occur in unary helper summaries.
type PHPShellQuote struct {
	Protection, Evidence string
}

// PHPShellQuotes lists the functions that quote a shell argument or command by name.
var PHPShellQuotes = declare(lang.PHP, TagCommand, map[string]PHPShellQuote{
	phpEscapeArg:     {Protection: "shell_quoted", Evidence: "shell_quote"},
	phpEscapeCommand: {Protection: "shell_quoted", Evidence: "shell_quote"},
})

// PHPDigitsGuard is the branch label for a string of digits.
const PHPDigitsGuard = "numeric_digits"

// PHPArrayMembership is also used in syntax checks for membership in a list.
const PHPArrayMembership = "in_array"

// PHPValidator records how each consumer treats a predicate. Its boolean
// result carries no content. Only a nonempty Guard describes its argument
// on the true branch. The other consumers each use a different subset.
type PHPValidator struct {
	Guard         string
	LogNonContent bool
	PresenceOnly  bool
	TwigText      bool
}

// PHPValidators maps each predicate name to the facts used by its readers.
var PHPValidators = declare(lang.PHP, TagValidation, map[string]PHPValidator{
	"is_numeric":       {Guard: "numeric", LogNonContent: true, TwigText: true},
	"ctype_digit":      {Guard: PHPDigitsGuard},
	"is_int":           {LogNonContent: true},
	"is_string":        {LogNonContent: true, PresenceOnly: true, TwigText: true},
	"is_array":         {LogNonContent: true, PresenceOnly: true, TwigText: true},
	"array_key_exists": {LogNonContent: true, PresenceOnly: true},
	PHPArrayMembership: {LogNonContent: true, TwigText: true},
	"is_uploaded_file": {},
	"is_file":          {},
	"file_exists":      {},
	"is_dir":           {},
})

const (
	// PHPFileGetContents names the call that reads a file into a string.
	PHPFileGetContents = "file_get_contents"
	// PHPFOpen names the call that opens a stream.
	PHPFOpen = "fopen"
	// PHPReadFile names the call that writes a file to output.
	PHPReadFile = "readfile"
	// PHPFile names the call that reads a file into an array.
	PHPFile = "file"
	// PHPFilePutContents names the call that writes content to a file.
	PHPFilePutContents = "file_put_contents"
	// PHPUnlink names the call that deletes a file.
	PHPUnlink = "unlink"
)

// PHPFileCall marks a file function in the reader's startup list.
type PHPFileCall struct{}

// PHPFileCalls lists the file operations shared by the call and path readers.
var PHPFileCalls = declare(lang.PHP, TagPath, map[string]PHPFileCall{
	PHPFileGetContents: {},
	PHPFOpen:           {},
	PHPReadFile:        {},
	PHPFile:            {},
	PHPFilePutContents: {},
	PHPUnlink:          {},
})
