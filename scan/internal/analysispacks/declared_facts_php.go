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
	// PHPPregReplace names the regular expression replacement function.
	PHPPregReplace = "preg_replace"
	// PHPStrIStr names the case-insensitive substring search.
	PHPStrIStr = "stristr"
	// PHPStrIPos names the case-insensitive position search.
	PHPStrIPos = "stripos"
	// PHPStrPos names the case-sensitive position search.
	PHPStrPos = "strpos"
	// PHPStrStr names the case-sensitive substring search.
	PHPStrStr = "strstr"
	// PHPSubstr names the substring operation also used in the recovery reader.
	PHPSubstr = "substr"
)

// PHPUnknownStringEffect describes a call for which the reader retains
// all argument dependencies with unknown protection.
type PHPUnknownStringEffect struct {
	TwigText bool // the PHP call belongs to the text set for Twig
}

// PHPUnknownStringEffects lists the bare names that share this effect.
var PHPUnknownStringEffects = declare(lang.PHP, tagContentEffect, map[string]PHPUnknownStringEffect{
	PHPPregReplace: {},
	PHPStrIStr:     {},
	PHPStrIPos:     {},
	PHPStrPos:      {},
	PHPStrStr:      {},
	PHPSubstr:      {TwigText: true},
})
