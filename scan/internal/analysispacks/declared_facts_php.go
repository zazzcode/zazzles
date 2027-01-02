package analysispacks

import (
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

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

// PHPContentEffects registers the catalog from php_effects.go. The caller
// keeps binding checks and applies these rows only at the content fallback.
var PHPContentEffects = declare(lang.PHP, tagContentEffect, phpContentEffects())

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

const (
	// PHPMD5 names the digest function used in unary summaries and Twig text.
	PHPMD5 = "md5"
	// PHPSHA1 names the other digest function used in unary summaries.
	PHPSHA1 = "sha1"
	// PHPHash names the bare function. The hasher method and SQL label are separate.
	PHPHash = "hash"
	// PHPHashHMAC names the keyed digest function used in argument checks.
	PHPHashHMAC = "hash_hmac"
	// PHPCRC32 names the checksum function in the digest group.
	PHPCRC32 = "crc32"
	// PHPPasswordHash names the function. The saved claim kind has its own spelling.
	PHPPasswordHash = "password_hash"
)

// PHPDigestCall records membership in unary summaries and the Twig text set.
// All six call results carry their arguments' dependencies as non-content.
type PHPDigestCall struct {
	Witness  bool
	TwigText bool
}

// PHPDigestCalls lists the bare digest function names used by the account reader.
var PHPDigestCalls = declare(lang.PHP, accountFamilyName, map[string]PHPDigestCall{
	PHPMD5:          {Witness: true, TwigText: true},
	PHPSHA1:         {Witness: true},
	PHPHash:         {},
	PHPHashHMAC:     {},
	PHPCRC32:        {},
	PHPPasswordHash: {},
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

// PHPIntegerConversion is the only numeric conversion in the plain SQL call set.
const PHPIntegerConversion = "intval"

// PHPCount is also used for a unary test on a lookup result.
const PHPCount = "count"

// PHPNumberResult distinguishes lengths and counts from conversions of
// argument one. Witness marks the subset accepted in unary helper summaries.
// TwigText marks the separate subset accepted by the Twig text reader.
type PHPNumberResult struct {
	Length   bool
	Witness  bool
	TwigText bool
}

// PHPNumberResults lists numeric conversions, counts and lengths by builtin name.
var PHPNumberResults = declare(lang.PHP, TagNumericResult, map[string]PHPNumberResult{
	PHPIntegerConversion: {Witness: true, TwigText: true},
	"floatval":           {Witness: true},
	"doubleval":          {Witness: true},
	PHPCount:             {Length: true, TwigText: true},
	"sizeof":             {Length: true},
	"strlen":             {Length: true, Witness: true, TwigText: true},
})

// PHPTrim is also a key in the plain call and transfer lists.
const PHPTrim = "trim"

// PHPStripSlashes is also a key in the plain call and transfer lists.
const PHPStripSlashes = "stripslashes"

// PHPStringTransform describes calls that keep the first argument's
// dependencies and treat any further arguments separately.
type PHPStringTransform struct {
	Witness  bool // the helper summary accepts one argument
	TwigText bool // the PHP call is in the text set for Twig
}

// PHPStringTransforms lists the bare names for the same string operation.
var PHPStringTransforms = declare(lang.PHP, tagContentEffect, map[string]PHPStringTransform{
	"strtoupper":       {Witness: true, TwigText: true},
	"strtolower":       {Witness: true, TwigText: true},
	PHPTrim:            {Witness: true, TwigText: true},
	"ltrim":            {Witness: true, TwigText: true},
	"rtrim":            {Witness: true, TwigText: true},
	"ucfirst":          {Witness: true, TwigText: true},
	"ucwords":          {Witness: true, TwigText: true},
	"strrev":           {Witness: true},
	"number_format":    {TwigText: true},
	"nl2br":            {Witness: true, TwigText: true},
	PHPStripSlashes:    {Witness: true},
	"strip_whitespace": {},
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

const (
	// PHPMySQLiConnect names the procedural connection function.
	PHPMySQLiConnect = "mysqli_connect"
	// PHPMySQLiQuery names the query function and the guard used by the query group.
	PHPMySQLiQuery = "mysqli_query"
	// PHPMySQLiRealQuery names the real_query function in the procedural group.
	PHPMySQLiRealQuery = "mysqli_real_query"
	// PHPMySQLiMultiQuery names the call for multiple statements.
	PHPMySQLiMultiQuery = "mysqli_multi_query"
	// PHPMySQLiPrepare names the statement preparation call.
	PHPMySQLiPrepare = "mysqli_prepare"
	// PHPMySQLiRealEscapeString names the string operation in the plain call list.
	PHPMySQLiRealEscapeString = "mysqli_real_escape_string"
	// PHPMySQLiFetchAssoc names the associative row fetch.
	PHPMySQLiFetchAssoc = "mysqli_fetch_assoc"
	// PHPMySQLiFetchArray names the array fetch.
	PHPMySQLiFetchArray = "mysqli_fetch_array"
	// PHPMySQLiFetchRow names the indexed row fetch.
	PHPMySQLiFetchRow = "mysqli_fetch_row"
	// PHPMySQLiFetchObject names the object fetch.
	PHPMySQLiFetchObject = "mysqli_fetch_object"
)

// PHPMySQLiCall records whether a procedural call belongs in the
// function selection list built at startup.
type PHPMySQLiCall struct {
	SelectFunction bool
}

// PHPMySQLiCalls lists the ten procedural names in the PHP call reader.
var PHPMySQLiCalls = declare(lang.PHP, tagSQL, map[string]PHPMySQLiCall{
	PHPMySQLiConnect:          {},
	PHPMySQLiQuery:            {SelectFunction: true},
	PHPMySQLiRealQuery:        {SelectFunction: true},
	PHPMySQLiMultiQuery:       {SelectFunction: true},
	PHPMySQLiPrepare:          {SelectFunction: true},
	PHPMySQLiRealEscapeString: {},
	PHPMySQLiFetchAssoc:       {},
	PHPMySQLiFetchArray:       {},
	PHPMySQLiFetchRow:         {},
	PHPMySQLiFetchObject:      {},
})

const (
	// PHPArrayMap maps array elements.
	PHPArrayMap = "array_map"
	// PHPArrayFilter filters array elements.
	PHPArrayFilter = "array_filter"
	// PHPArrayWalk visits array elements.
	PHPArrayWalk = "array_walk"
	// PHPArrayWalkRecursive visits nested array elements.
	PHPArrayWalkRecursive = "array_walk_recursive"
	// PHPArrayReduce reduces an array.
	PHPArrayReduce = "array_reduce"
	// PHPArrayFind finds an element.
	PHPArrayFind = "array_find"
	// PHPArrayFindKey finds an element key.
	PHPArrayFindKey = "array_find_key"
	// PHPArrayAny checks whether any element matches.
	PHPArrayAny = "array_any"
	// PHPArrayAll checks whether every element matches.
	PHPArrayAll = "array_all"
	// PHPUSort sorts values.
	PHPUSort = "usort"
	// PHPUASort sorts values while preserving keys.
	PHPUASort = "uasort"
	// PHPUKSort sorts keys.
	PHPUKSort = "uksort"
	// PHPArrayDiffUKey compares keys for a difference.
	PHPArrayDiffUKey = "array_diff_ukey"
	// PHPArrayUDiff compares values for a difference.
	PHPArrayUDiff = "array_udiff"
	// PHPArrayUDiffAssoc compares values for a difference with a key check.
	PHPArrayUDiffAssoc = "array_udiff_assoc"
	// PHPArrayUDiffUAssoc compares values and keys for a difference.
	PHPArrayUDiffUAssoc = "array_udiff_uassoc"
	// PHPArrayDiffUAssoc compares keys for a difference with a value check.
	PHPArrayDiffUAssoc = "array_diff_uassoc"
	// PHPArrayUIntersect compares values for an intersection.
	PHPArrayUIntersect = "array_uintersect"
	// PHPArrayUIntersectAssoc compares values for an intersection with a key check.
	PHPArrayUIntersectAssoc = "array_uintersect_assoc"
	// PHPArrayUIntersectUAssoc compares values and keys for an intersection.
	PHPArrayUIntersectUAssoc = "array_uintersect_uassoc"
	// PHPArrayIntersectUAssoc compares keys for an intersection with a value check.
	PHPArrayIntersectUAssoc = "array_intersect_uassoc"
	// PHPArrayIntersectUKey compares keys for an intersection.
	PHPArrayIntersectUKey = "array_intersect_ukey"
	// PHPCallUserFunc also identifies the single name used for method dispatch.
	PHPCallUserFunc = "call_user_func"
	// PHPCallUserFuncArray takes the arguments as an array.
	PHPCallUserFuncArray = "call_user_func_array"
	// PHPForwardStaticCall forwards a static call.
	PHPForwardStaticCall = "forward_static_call"
	// PHPForwardStaticCallArray forwards a static call with array arguments.
	PHPForwardStaticCallArray = "forward_static_call_array"
	// PHPIteratorApply applies a function to an iterator.
	PHPIteratorApply = "iterator_apply"
	// PHPPregReplaceCallback uses a replacement callback.
	PHPPregReplaceCallback = "preg_replace_callback"
	// PHPPregReplaceCallbackArray uses a set of replacement callbacks.
	PHPPregReplaceCallbackArray = "preg_replace_callback_array"
	// PHPMBEregReplaceCallback uses a multibyte replacement callback.
	PHPMBEregReplaceCallback = "mb_ereg_replace_callback"
	// PHPOBStart starts output buffering.
	PHPOBStart = "ob_start"
	// PHPSPLAutoloadRegister registers an autoloader.
	PHPSPLAutoloadRegister = "spl_autoload_register"
	// PHPRegisterShutdownFunction registers a shutdown callback.
	PHPRegisterShutdownFunction = "register_shutdown_function"
	// PHPRegisterTickFunction registers a tick callback.
	PHPRegisterTickFunction = "register_tick_function"
	// PHPSetErrorHandler sets an error handler.
	PHPSetErrorHandler = "set_error_handler"
	// PHPSetExceptionHandler sets an exception handler.
	PHPSetExceptionHandler = "set_exception_handler"
	// PHPHeaderRegisterCallback registers a header callback.
	PHPHeaderRegisterCallback = "header_register_callback"
)

// PHPCallback marks membership only. The reader checks the call and its arguments.
type PHPCallback struct{}

// phpCallbacks registers the keys of the callback switch. Keeping the switch
// avoids hashing the name on every free function call.
var phpCallbacks = declare(lang.PHP, tagCallback, map[string]PHPCallback{
	PHPArrayMap:                 {},
	PHPArrayFilter:              {},
	PHPArrayWalk:                {},
	PHPArrayWalkRecursive:       {},
	PHPArrayReduce:              {},
	PHPArrayFind:                {},
	PHPArrayFindKey:             {},
	PHPArrayAny:                 {},
	PHPArrayAll:                 {},
	PHPUSort:                    {},
	PHPUASort:                   {},
	PHPUKSort:                   {},
	PHPArrayDiffUKey:            {},
	PHPArrayUDiff:               {},
	PHPArrayUDiffAssoc:          {},
	PHPArrayUDiffUAssoc:         {},
	PHPArrayDiffUAssoc:          {},
	PHPArrayUIntersect:          {},
	PHPArrayUIntersectAssoc:     {},
	PHPArrayUIntersectUAssoc:    {},
	PHPArrayIntersectUAssoc:     {},
	PHPArrayIntersectUKey:       {},
	PHPCallUserFunc:             {},
	PHPCallUserFuncArray:        {},
	PHPForwardStaticCall:        {},
	PHPForwardStaticCallArray:   {},
	PHPIteratorApply:            {},
	PHPPregReplaceCallback:      {},
	PHPPregReplaceCallbackArray: {},
	PHPMBEregReplaceCallback:    {},
	PHPOBStart:                  {},
	PHPSPLAutoloadRegister:      {},
	PHPRegisterShutdownFunction: {},
	PHPRegisterTickFunction:     {},
	PHPSetErrorHandler:          {},
	PHPSetExceptionHandler:      {},
	PHPHeaderRegisterCallback:   {},
})

const (
	// PHPSymfonyGetPayload selects the request payload bag.
	PHPSymfonyGetPayload = "getPayload"
	// PHPSymfonyToArray reads the decoded request body.
	PHPSymfonyToArray = "toArray"
	// PHPSymfonyGetContent reads a request body or the uploaded content.
	PHPSymfonyGetContent = "getContent"
	// PHPSymfonyGet reads a field from a request or bag.
	PHPSymfonyGet = "get"
	// PHPSymfonyGetURI reads the full request URI.
	PHPSymfonyGetURI = "getUri"
	// PHPSymfonyGetRequestURI reads the requested URI.
	PHPSymfonyGetRequestURI = "getRequestUri"
	// PHPSymfonyGetPathInfo reads the URL path.
	PHPSymfonyGetPathInfo = "getPathInfo"
	// PHPSymfonyGetQueryString reads the query string.
	PHPSymfonyGetQueryString = "getQueryString"
	// PHPSymfonyGetSchemeAndHTTPHost reads the scheme and host.
	PHPSymfonyGetSchemeAndHTTPHost = "getSchemeAndHttpHost"
	// PHPSymfonyGetHost reads the host.
	PHPSymfonyGetHost = "getHost"
	// PHPSymfonyGetClientIP reads the client IP address.
	PHPSymfonyGetClientIP = "getClientIp"
	// PHPSymfonyGetClientIPs reads the list of client IP addresses.
	PHPSymfonyGetClientIPs = "getClientIps"
	// PHPSymfonyGetMethod reads the request method.
	PHPSymfonyGetMethod = "getMethod"
	// PHPSymfonyIsMethod tests the request method.
	PHPSymfonyIsMethod = "isMethod"
	// PHPSymfonyGetString reads a string from a bag.
	PHPSymfonyGetString = "getString"
	// PHPSymfonyAll reads the fields of a supported bag.
	PHPSymfonyAll = "all"
	// PHPSymfonyHas checks for a query field.
	PHPSymfonyHas = "has"
	// PHPSymfonyGetInt reads an integer field.
	PHPSymfonyGetInt = "getInt"
	// PHPSymfonyGetBoolean reads a boolean field.
	PHPSymfonyGetBoolean = "getBoolean"
	// PHPSymfonyGetDigits reads the digits in a field.
	PHPSymfonyGetDigits = "getDigits"
	// PHPSymfonyGetAlpha reads the letters in a field.
	PHPSymfonyGetAlpha = "getAlpha"
	// PHPSymfonyGetAlnum reads letters and digits in a field.
	PHPSymfonyGetAlnum = "getAlnum"
	// PHPSymfonyGetEnum reads an enumeration field.
	PHPSymfonyGetEnum = "getEnum"
	// PHPSymfonyGetClientOriginalName reads the client filename.
	PHPSymfonyGetClientOriginalName = "getClientOriginalName"
	// PHPSymfonyGetClientOriginalExtension reads the extension in the client filename.
	PHPSymfonyGetClientOriginalExtension = "getClientOriginalExtension"
	// PHPSymfonyGetClientMIMEType reads the media type supplied by the client.
	PHPSymfonyGetClientMIMEType = "getClientMimeType"
	// PHPSymfonyGuessExtension infers an extension from the contents.
	PHPSymfonyGuessExtension = "guessExtension"
	// PHPSymfonyGetMIMEType reads the media type inferred from the contents.
	PHPSymfonyGetMIMEType = "getMimeType"
	// PHPSymfonyGetPathname returns the path of the uploaded file.
	PHPSymfonyGetPathname = "getPathname"
	// PHPSymfonyGetRealPath returns the resolved path of the uploaded file.
	PHPSymfonyGetRealPath = "getRealPath"
)

// The guard and upload readers compare these seven names after lowercasing.
const (
	// PHPSymfonyGetClientIPLower is the folded form of PHPSymfonyGetClientIP.
	PHPSymfonyGetClientIPLower = "getclientip"
	// PHPSymfonyGetClientIPsLower is the folded form of PHPSymfonyGetClientIPs.
	PHPSymfonyGetClientIPsLower = "getclientips"
	// PHPSymfonyGetClientOriginalNameLower is the folded form of PHPSymfonyGetClientOriginalName.
	PHPSymfonyGetClientOriginalNameLower = "getclientoriginalname"
	// PHPSymfonyGetClientOriginalExtensionLower is the folded form of PHPSymfonyGetClientOriginalExtension.
	PHPSymfonyGetClientOriginalExtensionLower = "getclientoriginalextension"
	// PHPSymfonyGetClientMIMETypeLower is the folded form of PHPSymfonyGetClientMIMEType.
	PHPSymfonyGetClientMIMETypeLower = "getclientmimetype"
	// PHPSymfonyGuessExtensionLower is the folded form of PHPSymfonyGuessExtension.
	PHPSymfonyGuessExtensionLower = "guessextension"
	// PHPSymfonyGetMIMETypeLower is the folded form of PHPSymfonyGetMIMEType.
	PHPSymfonyGetMIMETypeLower = "getmimetype"
)

// PHPSymfonyInputMethod identifies a request, bag or upload method.
// The receiver and arguments determine its result in the reader.
type PHPSymfonyInputMethod struct{}

// Register the exact spellings. The reader uses the keys in its compiled switches.
var phpSymfonyInputMethods = declare(lang.PHP, tagInput, map[string]PHPSymfonyInputMethod{
	PHPSymfonyGetPayload:                 {},
	PHPSymfonyToArray:                    {},
	PHPSymfonyGetContent:                 {},
	PHPSymfonyGet:                        {},
	PHPSymfonyGetURI:                     {},
	PHPSymfonyGetRequestURI:              {},
	PHPSymfonyGetPathInfo:                {},
	PHPSymfonyGetQueryString:             {},
	PHPSymfonyGetSchemeAndHTTPHost:       {},
	PHPSymfonyGetHost:                    {},
	PHPSymfonyGetClientIP:                {},
	PHPSymfonyGetClientIPs:               {},
	PHPSymfonyGetMethod:                  {},
	PHPSymfonyIsMethod:                   {},
	PHPSymfonyGetString:                  {},
	PHPSymfonyAll:                        {},
	PHPSymfonyHas:                        {},
	PHPSymfonyGetInt:                     {},
	PHPSymfonyGetBoolean:                 {},
	PHPSymfonyGetDigits:                  {},
	PHPSymfonyGetAlpha:                   {},
	PHPSymfonyGetAlnum:                   {},
	PHPSymfonyGetEnum:                    {},
	PHPSymfonyGetClientOriginalName:      {},
	PHPSymfonyGetClientOriginalExtension: {},
	PHPSymfonyGetClientMIMEType:          {},
	PHPSymfonyGuessExtension:             {},
	PHPSymfonyGetMIMEType:                {},
	PHPSymfonyGetPathname:                {},
	PHPSymfonyGetRealPath:                {},
})

// PHPDie is also the only bare name checked by the PHP path reader.
const PHPDie = "die"

// PHPExitCall marks a function name the PHP reader treats as ending a path.
type PHPExitCall struct{}

// PHPExitCalls uses the name prepared by each caller.
var PHPExitCalls = declare(lang.PHP, tagControlFlow, map[string]PHPExitCall{
	PHPDie: {},
	"exit": {},
})

// PHPDoctrineFluentSetter marks a method that returns the builder or
// query without contributing text or a parameter.
type PHPDoctrineFluentSetter struct{}

// PHPDoctrineFluentSetters lists the names shared by both receiver paths.
// The PHP reader folds case before choosing a path.
var PHPDoctrineFluentSetters = declare(lang.PHP, tagSQL, map[string]PHPDoctrineFluentSetter{
	"setmaxresults": {}, "setfirstresult": {}, "distinct": {},
	"resetdqlpart": {}, "resetdqlparts": {}, "sethint": {},
	"sethydrationmode": {}, "setlockmode": {}, "setfetchmode": {},
	"setcacheable": {}, "setcacheregion": {}, "setcachemode": {}, "setlifetime": {},
	"usequerycache": {}, "setquerycachelifetime": {},
	"enableresultcache": {}, "disableresultcache": {},
	"setresultcachelifetime": {}, "setresultcacheid": {},
})

// PHPDoctrineTextRange describes which builder arguments can supply text.
type PHPDoctrineTextRange uint8

const (
	// PHPDoctrineAllArgs considers the entire argument list.
	PHPDoctrineAllArgs PHPDoctrineTextRange = iota
	// PHPDoctrinePart selects the second argument after the part name.
	PHPDoctrinePart
	// PHPDoctrineCondition selects the fourth argument of a join.
	PHPDoctrineCondition
)

// PHPDoctrineBuilderText marks a builder operation with a text range.
// Root marks the methods that name an entity. SelectFunction is the
// separate startup choice for reading functions by the operation name.
type PHPDoctrineBuilderText struct {
	Range                PHPDoctrineTextRange
	Root, SelectFunction bool
}

// PHPDoctrineBuilderTexts describes the existing builder text methods.
var PHPDoctrineBuilderTexts = declare(lang.PHP, tagSQL, map[string]PHPDoctrineBuilderText{
	"where": {SelectFunction: true}, "andwhere": {SelectFunction: true}, "orwhere": {SelectFunction: true},
	"having": {SelectFunction: true}, "andhaving": {SelectFunction: true}, "orhaving": {SelectFunction: true},
	"orderby": {SelectFunction: true}, "addorderby": {SelectFunction: true},
	"groupby": {SelectFunction: true}, "addgroupby": {SelectFunction: true},
	"select": {}, "addselect": {}, "set": {}, "indexby": {},
	"from": {Root: true}, "update": {Root: true}, "delete": {Root: true},
	"add":  {Range: PHPDoctrinePart},
	"join": {Range: PHPDoctrineCondition}, "innerjoin": {Range: PHPDoctrineCondition}, "leftjoin": {Range: PHPDoctrineCondition},
})

// PHPDoctrineDBALOperation distinguishes the existing kinds of DBAL call.
// Zero denotes an unknown method.
type PHPDoctrineDBALOperation uint8

const (
	// PHPDBALPrepare makes a statement without running it.
	PHPDBALPrepare PHPDoctrineDBALOperation = iota + 1
	// PHPDBALBind binds an explicit parameter to a statement.
	PHPDBALBind
	// PHPDBALQuery executes and keeps the result.
	PHPDBALQuery
	// PHPDBALStatement executes and discards the result.
	PHPDBALStatement
	// PHPDBALFetch reads a row from the result.
	PHPDBALFetch
	// PHPDBALFetchOne projects a single column when there is exactly one.
	PHPDBALFetchOne
)

// PHPDoctrineDBALMethod gives the operation and the independent
// startup choice to read functions containing its last name.
type PHPDoctrineDBALMethod struct {
	Operation      PHPDoctrineDBALOperation
	SelectFunction bool
}

// PHPDoctrineDBALMethods describes DBAL names after the PHP reader folds case.
var PHPDoctrineDBALMethods = declare(lang.PHP, tagSQL, map[string]PHPDoctrineDBALMethod{
	"prepare":             {Operation: PHPDBALPrepare, SelectFunction: true},
	"bindparam":           {Operation: PHPDBALBind},
	"bindvalue":           {Operation: PHPDBALBind},
	"executequery":        {Operation: PHPDBALQuery, SelectFunction: true},
	"executestatement":    {Operation: PHPDBALStatement, SelectFunction: true},
	"fetchone":            {Operation: PHPDBALFetchOne},
	"fetchassociative":    {Operation: PHPDBALFetch},
	"fetchnumeric":        {Operation: PHPDBALFetch},
	"fetchallassociative": {Operation: PHPDBALFetch},
	"fetchallnumeric":     {Operation: PHPDBALFetch},
	"fetchfirstcolumn":    {Operation: PHPDBALFetch},
	"iterateassociative":  {Operation: PHPDBALFetch},
})

// PHPDoctrineORMOperation distinguishes actions on Doctrine ORM
// receivers. Zero means there is no action in this table.
type PHPDoctrineORMOperation uint8

const (
	// PHPORMRegistryManager returns the registry's manager.
	PHPORMRegistryManager PHPDoctrineORMOperation = iota + 1
	// PHPORMRepositoryManager returns the repository's manager.
	PHPORMRepositoryManager
	// PHPORMConnection returns the manager's connection.
	PHPORMConnection
	// PHPORMRepository returns a repository for a class.
	PHPORMRepository
	// PHPORMBuilder starts a builder on a manager or a repository.
	PHPORMBuilder
	// PHPORMNewQuery starts a query with the first operand.
	PHPORMNewQuery
	// PHPORMBuilderQuery turns a builder into a distinct query.
	PHPORMBuilderQuery
	// PHPORMMany runs a query and can request multiple entities.
	PHPORMMany
	// PHPORMOne runs a query and can request one entity.
	PHPORMOne
	// PHPORMScalar runs a query without requesting an entity.
	PHPORMScalar
	// PHPORMText adds the first argument as query text.
	PHPORMText
	// PHPORMParameter binds the second argument.
	PHPORMParameter
	// PHPORMParameters binds the first argument.
	PHPORMParameters
)

// PHPDoctrineORMMethod keeps the startup selection separate from
// the operation. The reader checks which receivers admit the operation.
type PHPDoctrineORMMethod struct {
	Operation      PHPDoctrineORMOperation
	SelectFunction bool
}

// PHPDoctrineORMMethods holds ORM methods after the reader folds case.
// Finders and builder text keep their own dispatch rules.
var PHPDoctrineORMMethods = declare(lang.PHP, tagSQL, map[string]PHPDoctrineORMMethod{
	"getmanager":            {Operation: PHPORMRegistryManager},
	"getentitymanager":      {Operation: PHPORMRepositoryManager},
	"getconnection":         {Operation: PHPORMConnection},
	"getrepository":         {Operation: PHPORMRepository},
	"createquerybuilder":    {Operation: PHPORMBuilder},
	"createquery":           {Operation: PHPORMNewQuery, SelectFunction: true},
	"createnativequery":     {Operation: PHPORMNewQuery, SelectFunction: true},
	"getquery":              {Operation: PHPORMBuilderQuery},
	"getresult":             {Operation: PHPORMMany},
	"getarrayresult":        {Operation: PHPORMMany},
	"toiterable":            {Operation: PHPORMMany},
	"execute":               {Operation: PHPORMMany},
	"getoneornullresult":    {Operation: PHPORMOne},
	"getsingleresult":       {Operation: PHPORMOne},
	"getsinglescalarresult": {Operation: PHPORMScalar},
	"getscalarresult":       {Operation: PHPORMScalar},
	"getsinglecolumnresult": {Operation: PHPORMScalar},
	"setdql":                {Operation: PHPORMText, SelectFunction: true},
	"setsql":                {Operation: PHPORMText, SelectFunction: true},
	"setparameter":          {Operation: PHPORMParameter},
	"setparameters":         {Operation: PHPORMParameters},
})

// PHPDoctrineFinderOperation distinguishes the arguments and results
// of repository finders. Zero means no finder matched.
type PHPDoctrineFinderOperation uint8

const (
	// PHPFinderID uses a single identifier.
	PHPFinderID PHPDoctrineFinderOperation = iota + 1
	// PHPFinderAll returns all rows without a criterion.
	PHPFinderAll
	// PHPFinderBy accepts an array or a field named by a method suffix.
	PHPFinderBy
	// PHPFinderCount records the criteria but returns no entity.
	PHPFinderCount
)

const (
	// PHPDoctrineFind is also the only finder accepted on a manager.
	PHPDoctrineFind = "find"
	// PHPDoctrineFindBy is both a complete name and a field prefix.
	PHPDoctrineFindBy = "findby"
	// PHPDoctrineFindOneBy is the single-result counterpart of PHPDoctrineFindBy.
	PHPDoctrineFindOneBy = "findoneby"
)

// PHPDoctrineFinder describes a complete finder method after case folding.
type PHPDoctrineFinder struct {
	Operation PHPDoctrineFinderOperation
	Many      bool
}

// PHPDoctrineFinders lists complete method names, including both
// By methods with no field suffix.
var PHPDoctrineFinders = declare(lang.PHP, tagSQL, map[string]PHPDoctrineFinder{
	PHPDoctrineFind:      {Operation: PHPFinderID},
	"findall":            {Operation: PHPFinderAll, Many: true},
	PHPDoctrineFindBy:    {Operation: PHPFinderBy, Many: true},
	PHPDoctrineFindOneBy: {Operation: PHPFinderBy},
	"count":              {Operation: PHPFinderCount},
})

// PHPDoctrineMagicFinder describes a prefix followed by a field name.
type PHPDoctrineMagicFinder PHPDoctrineFinder

// PHPDoctrineMagicFinders holds only the prefixes that admit a suffix.
var PHPDoctrineMagicFinders = declare(lang.PHP, tagSQL, map[string]PHPDoctrineMagicFinder{
	PHPDoctrineFindBy:    {Operation: PHPFinderBy, Many: true},
	PHPDoctrineFindOneBy: {Operation: PHPFinderBy},
})

// The PHP file keeps one language's declarations together for registration
// and the owner check. Receiver resolution and storage stay in langphp.
const (
	// PHPDoctrineManagerClass is the spelling on an issued manager.
	PHPDoctrineManagerClass = `Doctrine\ORM\EntityManagerInterface`
	// PHPDoctrineConnectionClass is the spelling on an issued connection.
	PHPDoctrineConnectionClass = `Doctrine\DBAL\Connection`
)

// PHPDoctrineReceiver describes a class. A manager handle alone does
// not make a receiver an entity manager.
type PHPDoctrineReceiver struct {
	Handle        string
	EntityManager bool
}

// PHPDoctrineReceivers uses fully qualified, lower-case class names.
var PHPDoctrineReceivers = declare(lang.PHP, tagSQL, map[string]PHPDoctrineReceiver{
	strings.ToLower(PHPDoctrineConnectionClass): {Handle: "doctrine_connection"},
	strings.ToLower(PHPDoctrineManagerClass):    {Handle: "doctrine_manager", EntityManager: true},
	`doctrine\orm\entitymanager`:                {Handle: "doctrine_manager", EntityManager: true},
	`doctrine\persistence\objectmanager`:        {Handle: "doctrine_manager"},
	`doctrine\persistence\managerregistry`:      {Handle: "doctrine_registry"},
})

// PHPDoctrineRepositoryBase marks a repository ancestor.
type PHPDoctrineRepositoryBase struct{}

// PHPDoctrineRepositoryBases uses the qualified name of a base class.
var PHPDoctrineRepositoryBases = declare(lang.PHP, tagSQL, map[string]PHPDoctrineRepositoryBase{
	`doctrine\bundle\doctrinebundle\repository\serviceentityrepository`: {},
	`doctrine\orm\entityrepository`:                                     {},
})

// PHPDoctrineManagerProperty marks a repository property on $this.
type PHPDoctrineManagerProperty struct{}

// PHPDoctrineManagerProperties matches the original case.
var PHPDoctrineManagerProperties = declare(lang.PHP, tagSQL, map[string]PHPDoctrineManagerProperty{
	"_em": {},
})

// PHPDoctrineStorageOperation identifies an entity manager action.
type PHPDoctrineStorageOperation uint8

const (
	// PHPDoctrinePersist manages the first object.
	PHPDoctrinePersist PHPDoctrineStorageOperation = iota + 1
	// PHPDoctrineFlush consumes the call without changing a record.
	PHPDoctrineFlush
	// PHPDoctrineRemove checks the first value for a delete.
	PHPDoctrineRemove
)

// PHPDoctrineStorageMethod supplies the action before SQL method folding.
type PHPDoctrineStorageMethod struct{ Operation PHPDoctrineStorageOperation }

// PHPDoctrineStorageMethods matches the exact method spelling.
var PHPDoctrineStorageMethods = declare(lang.PHP, tagSQL, map[string]PHPDoctrineStorageMethod{
	"persist": {Operation: PHPDoctrinePersist},
	"flush":   {Operation: PHPDoctrineFlush},
	"remove":  {Operation: PHPDoctrineRemove},
})

// PHPMailMethod identifies which list receives a message argument.
type PHPMailMethod uint8

const (
	// PHPMailRecipient adds a recipient.
	PHPMailRecipient PHPMailMethod = iota + 1
	// PHPMailContent adds part of the message.
	PHPMailContent
)

// PHPMailMethods matches the folded method on an existing message.
var PHPMailMethods = declare(lang.PHP, accountFamilyName, map[string]PHPMailMethod{
	"to":      PHPMailRecipient,
	"addto":   PHPMailRecipient,
	"cc":      PHPMailRecipient,
	"addcc":   PHPMailRecipient,
	"bcc":     PHPMailRecipient,
	"addbcc":  PHPMailRecipient,
	"html":    PHPMailContent,
	"text":    PHPMailContent,
	"subject": PHPMailContent,
	"context": PHPMailContent,
})

// PHPSecretSource selects the argument rule for a fresh account value.
// Zero leaves the existing value handling in place.
type PHPSecretSource uint8

const (
	// PHPSecretBytes takes a byte count.
	PHPSecretBytes PHPSecretSource = iota + 1
	// PHPSecretInterval takes two inclusive bounds.
	PHPSecretInterval
	// PHPSecretWeak leaves the count unknown.
	PHPSecretWeak
)

// PHPSecretSources groups the two source choices under the same folded name.
var PHPSecretSources = declare(lang.PHP, accountFamilyName, map[string]PHPSecretSource{
	"random_bytes":                PHPSecretBytes,
	"random_int":                  PHPSecretInterval,
	"openssl_random_pseudo_bytes": PHPSecretBytes,
	"uniqid":                      PHPSecretWeak,
	"mt_rand":                     PHPSecretWeak,
	"rand":                        PHPSecretWeak,
	"lcg_value":                   PHPSecretWeak,
	"microtime":                   PHPSecretWeak,
	"time":                        PHPSecretWeak,
})

// PHPInvocationMethod is the zero-based position of a method in a callable object search.
type PHPInvocationMethod uint8

// PHPInvocationMethods gives the order in which an object can supply a function.
var PHPInvocationMethods = declare(lang.PHP, tagNameResolution, map[string]PHPInvocationMethod{
	"__invoke": 0,
	"handle":   1,
	"process":  2,
})

const (
	// PHPSymfonyPropertyQuery selects the bag for URL parameters.
	PHPSymfonyPropertyQuery = "query"
	// PHPSymfonyPropertyRequest selects the bag for submitted form data.
	PHPSymfonyPropertyRequest = "request"
	// PHPSymfonyPropertyAttributes selects the bag for request attributes.
	PHPSymfonyPropertyAttributes = "attributes"
	// PHPSymfonyPropertyCookies selects the bag for cookies.
	PHPSymfonyPropertyCookies = "cookies"
	// PHPSymfonyPropertyHeaders selects the bag for request headers.
	PHPSymfonyPropertyHeaders = "headers"
	// PHPSymfonyPropertyFiles selects the bag for uploaded files.
	PHPSymfonyPropertyFiles = "files"
	// PHPSymfonyPropertyServer selects the bag for server values.
	PHPSymfonyPropertyServer = "server"
)

// PHPSymfonyRequestProperty marks a property that returns a request bag.
type PHPSymfonyRequestProperty struct{}

// The reader uses these constants in its compiled switch after checking the binding.
var phpSymfonyRequestProperties = declare(lang.PHP, tagInput, map[string]PHPSymfonyRequestProperty{
	PHPSymfonyPropertyQuery:      {},
	PHPSymfonyPropertyRequest:    {},
	PHPSymfonyPropertyAttributes: {},
	PHPSymfonyPropertyCookies:    {},
	PHPSymfonyPropertyHeaders:    {},
	PHPSymfonyPropertyFiles:      {},
	PHPSymfonyPropertyServer:     {},
})
