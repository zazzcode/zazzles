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
	// "executable" and "shell" without a keyword. A row sets both or neither: the reader asks
	// ShellAt whether there are any. Without them the call takes the options only by keyword.
	ExecutableAt, ShellAt int
	// Summarized: a helper function that makes this call can be summarized (nativeCall).
	Summarized bool
}

// PythonCommandCalls are the process calls of Python by their qualified name.
var PythonCommandCalls = declare(lang.Python, TagCommand, map[string]PythonCommandCall{
	"os.system":               {Contract: PythonOSContract, Shell: true, Param: "command", Summarized: true},
	"os.popen":                {Contract: PythonOSContract, Shell: true, Param: "cmd", Summarized: true},
	"subprocess.run":          {Contract: PythonSubprocessID, Param: "args", Summarized: true},
	"subprocess.Popen":        {Contract: PythonSubprocessID, Param: "args", ExecutableAt: 2, ShellAt: 7, Summarized: true},
	"subprocess.call":         {Contract: PythonSubprocessID, Param: "args", Summarized: true},
	"subprocess.check_call":   {Contract: PythonSubprocessID, Param: "args", Summarized: true},
	"subprocess.check_output": {Contract: PythonSubprocessID, Param: "args", Summarized: true},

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

// PythonPathCall describes a directory operation or an archive opener.
type PythonPathCall struct {
	Contract    string
	Keyword     string // first argument when passed by name
	Destination string // second path keyword, when required
	Role        string // fixed for directories, selected by mode for archives
	TarReceiver bool   // the result can receive extractall
}

const pythonTarFile = "tarfile.TarFile"

// PythonTarExtractOperation is the saved method name on a TarFile result.
const PythonTarExtractOperation = pythonTarFile + ".extractall"

// PythonPathCalls holds qualified calls whose first argument names a directory or archive.
var PythonPathCalls = declare(lang.Python, TagPath, map[string]PythonPathCall{
	"os.listdir":      {Contract: PythonDirectoryContract, Keyword: "path", Role: "read"},
	"os.scandir":      {Contract: PythonDirectoryContract, Keyword: "path", Role: "read"},
	"os.walk":         {Contract: PythonDirectoryContract, Keyword: "top", Role: "read"},
	"os.mkdir":        {Contract: PythonDirectoryContract, Keyword: "path", Role: "write"},
	"os.makedirs":     {Contract: PythonDirectoryContract, Keyword: "name", Role: "write"},
	"os.rmdir":        {Contract: PythonDirectoryContract, Keyword: "path", Role: "delete"},
	"os.removedirs":   {Contract: PythonDirectoryContract, Keyword: "name", Role: "delete"},
	"shutil.rmtree":   {Contract: PythonDirectoryContract, Keyword: "path", Role: "delete"},
	"os.rename":       {Contract: PythonDirectoryContract, Keyword: "src", Destination: "dst", Role: "write"},
	"os.replace":      {Contract: PythonDirectoryContract, Keyword: "src", Destination: "dst", Role: "write"},
	"shutil.copytree": {Contract: PythonDirectoryContract, Keyword: "src", Destination: "dst", Role: "write"},

	"tarfile.open":          {Contract: PythonArchiveContract, Keyword: "name", TarReceiver: true},
	pythonTarFile:           {Contract: PythonArchiveContract, Keyword: "name", TarReceiver: true},
	pythonTarFile + ".open": {Contract: PythonArchiveContract, Keyword: "name", TarReceiver: true},
	"bz2.open":              {Contract: PythonArchiveContract, Keyword: "filename"},
	"bz2.BZ2File":           {Contract: PythonArchiveContract, Keyword: "filename"},
	"gzip.open":             {Contract: PythonArchiveContract, Keyword: "filename"},
	"gzip.GzipFile":         {Contract: PythonArchiveContract, Keyword: "filename"},
	"lzma.open":             {Contract: PythonArchiveContract, Keyword: "filename"},
	"lzma.LZMAFile":         {Contract: PythonArchiveContract, Keyword: "filename"},
})

// PythonNetworkClient describes how a qualified client call takes its destination.
type PythonNetworkClient struct {
	Keyword       string
	QualifiedOnly bool // omit the short name from the function index
}

// PythonNetworkClients holds standard library clients matched by the Python reader.
var PythonNetworkClients = declare(lang.Python, tagSSRF, map[string]PythonNetworkClient{
	"ftplib.FTP":                         {Keyword: "host"},
	"ftplib.FTP_TLS":                     {Keyword: "host"},
	"smtplib.SMTP":                       {Keyword: "host"},
	"smtplib.SMTP_SSL":                   {Keyword: "host"},
	"smtplib.LMTP":                       {Keyword: "host"},
	"poplib.POP3":                        {Keyword: "host"},
	"poplib.POP3_SSL":                    {Keyword: "host"},
	"imaplib.IMAP4":                      {Keyword: "host"},
	"imaplib.IMAP4_SSL":                  {Keyword: "host"},
	"telnetlib.Telnet":                   {Keyword: "host"},
	"socket.create_connection":           {Keyword: "address"}, // a (host, port) pair
	"asyncio.open_connection":            {Keyword: "host"},
	"xmlrpc.client.ServerProxy":          {Keyword: "uri"},
	"xmlrpc.client.Server":               {Keyword: "uri", QualifiedOnly: true}, // Server alone is too common
	"urllib.robotparser.RobotFileParser": {Keyword: "url"},                      // read() requests it
})

// PythonFlaskRedirect also identifies a non-HTML response in the framework reader.
const PythonFlaskRedirect = "flask.redirect"

// PythonRedirect names the keyword used for a redirect destination.
type PythonRedirect struct {
	Keyword string
}

// PythonRedirects holds redirect functions and response classes by qualified name.
var PythonRedirects = declare(lang.Python, tagRedirect, map[string]PythonRedirect{
	PythonFlaskRedirect:                         {Keyword: "location"},
	"django.shortcuts.redirect":                 {Keyword: "to"},
	"django.http.HttpResponseRedirect":          {Keyword: "redirect_to"},
	"django.http.HttpResponsePermanentRedirect": {Keyword: "redirect_to"},
	"starlette.responses.RedirectResponse":      {Keyword: "url"},
	"fastapi.responses.RedirectResponse":        {Keyword: "url"},
	"aiohttp.web.HTTPFound":                     {Keyword: "location"},
	"aiohttp.web.HTTPMovedPermanently":          {Keyword: "location"},
	"aiohttp.web.HTTPSeeOther":                  {Keyword: "location"},
})

// The reader also uses these names in its existing switches and smaller sets.
const (
	// PythonPathClass names the Path constructor and the prefix of saved file operations.
	PythonPathClass = "pathlib.Path"
	// PythonPathJoin is also evaluated for statically known path components.
	PythonPathJoin = "os.path.join"
	// PythonPathDirname selects the directory part of a statically known path.
	PythonPathDirname = "os.path.dirname"
	// PythonPathBasename selects the last component of a statically known path.
	PythonPathBasename = "os.path.basename"
	// PythonPathNormpath also identifies path normalization in the WSGI reader.
	PythonPathNormpath = "os.path.normpath"
	// PythonPosixNormpath is the POSIX spelling used by the same WSGI reader.
	PythonPosixNormpath = "posixpath.normpath"
	// PythonUnquote identifies percent decoding in path, value and summary readers.
	PythonUnquote = "urllib.parse.unquote"
	// PythonUnquotePlus identifies the decoder that also treats plus as a space.
	PythonUnquotePlus = "urllib.parse.unquote_plus"
	// PythonSecureFilename is the file name transform used in path evidence.
	PythonSecureFilename = "werkzeug.utils.secure_filename"
	// PythonOpen names the builtin and the pathlib method. The HTTP method is independent.
	PythonOpen = "open"
)

// PythonPathTransform describes a qualified path operation. Only constructors
// bind a path object. Membership alone says nothing about containment.
type PythonPathTransform struct {
	Constructor bool
}

// PythonPathTransforms combines functions and constructors so the reader can
// recognize either with one lookup.
var PythonPathTransforms = declare(lang.Python, TagPath, map[string]PythonPathTransform{
	PythonPathJoin:       {},
	"os.path.abspath":    {},
	PythonPathNormpath:   {},
	"os.path.realpath":   {},
	PythonPathBasename:   {},
	PythonPathDirname:    {},
	"os.path.relpath":    {},
	"os.path.commonpath": {},
	"os.path.isabs":      {},
	"os.path.expanduser": {},
	"os.path.normcase":   {},
	"posixpath.join":     {},
	"posixpath.abspath":  {},
	PythonPosixNormpath:  {},
	"posixpath.realpath": {},
	"posixpath.basename": {},
	"posixpath.dirname":  {},
	PythonUnquote:        {},
	PythonUnquotePlus:    {},
	"os.getcwd":          {},
	PythonSecureFilename: {},

	PythonPathClass:         {Constructor: true},
	"pathlib.PurePath":      {Constructor: true},
	"pathlib.PosixPath":     {Constructor: true},
	"pathlib.PurePosixPath": {Constructor: true},
})

const (
	// PythonUnquoteToBytes names the decoder that returns bytes.
	PythonUnquoteToBytes = "urllib.parse.unquote_to_bytes"
	// PythonParseQS names the query parser that groups values by key.
	PythonParseQS = "urllib.parse.parse_qs"
	// PythonParseQSL names the query parser that returns a list of pairs.
	PythonParseQSL = "urllib.parse.parse_qsl"
)

// PythonDecodeCall marks a qualified call that transfers argument content through decoding.
type PythonDecodeCall struct{}

// PythonDecodeCalls lists percent decoders and the query parsers that also decode.
var PythonDecodeCalls = declare(lang.Python, tagContentEffect, map[string]PythonDecodeCall{
	PythonUnquote: {}, PythonUnquotePlus: {}, PythonUnquoteToBytes: {},
	PythonParseQS: {}, PythonParseQSL: {},
})

// PythonPathMethod marks an attribute that the reader accepts as a path step.
type PythonPathMethod struct{}

// PythonPathMethods is keyed by the attribute alone, independent of file operations.
var PythonPathMethods = declare(lang.Python, TagPath, map[string]PythonPathMethod{
	PathResolveName:      {},
	"joinpath":           {},
	"absolute":           {},
	"with_name":          {},
	"with_suffix":        {},
	"expanduser":         {},
	PathRelativeToName:   {},
	PathIsRelativeToName: {},
})

// PythonFileMethod describes a file operation on a bound pathlib receiver.
type PythonFileMethod struct {
	Role    string // open gets its role from the mode argument
	Content string // keyword for the data being written, if any
}

// PythonFileMethods also supplies the method names for the function index.
var PythonFileMethods = declare(lang.Python, TagPath, map[string]PythonFileMethod{
	"read_text":   {Role: "read"},
	"read_bytes":  {Role: "read"},
	"write_text":  {Role: "write", Content: "data"},
	"write_bytes": {Role: "write", Content: "data"},
	PythonOpen:    {},
	"unlink":      {Role: "delete"},
})

// These final names supplement the projections of qualified operations used to
// select functions for reading. A match alone says nothing about a call’s receiver.

const (
	// PythonEval is the eval builtin also recognized by the binding and summary readers.
	PythonEval = "eval"
	// PythonExec is the exec builtin also recognized by the binding and summary readers.
	PythonExec = "exec"
	// PythonCompile is the builtin with separate handling for a source keyword.
	PythonCompile = "compile"
	// PythonFromString is the method on a bound template environment.
	PythonFromString = "from_string"
)

// PythonCodeRoot marks the final name of a code or template source operation.
type PythonCodeRoot struct{}

// PythonCodeRoots contributes final names to the Python function index.
var PythonCodeRoots = declare(lang.Python, TagCode, map[string]PythonCodeRoot{
	PythonEval:               {},
	PythonExec:               {},
	PythonCompile:            {},
	"Template":               {},
	PythonFromString:         {},
	"render_template_string": {},
})

const (
	// PythonExtractAll is the extraction method on a tar archive.
	PythonExtractAll = "extractall"
	// PythonSave is the method on an uploaded file.
	PythonSave = "save"
)

// PythonPathRoot marks the final name of a file or directory operation.
type PythonPathRoot struct{}

// PythonPathRoots contributes final names to the Python function index.
var PythonPathRoots = declare(lang.Python, TagPath, map[string]PythonPathRoot{
	"remove":              {},
	"copy":                {},
	"copy2":               {},
	"copyfile":            {},
	"move":                {},
	PythonExtractAll:      {},
	PythonSave:            {},
	"send_file":           {},
	"send_from_directory": {},
	"FileResponse":        {},
})

const (
	// PythonLoad is the single-object load operation.
	PythonLoad = "load"
	// PythonLoads is the load operation on serialized data.
	PythonLoads = "loads"
	// PythonLoadAll is the operation for a stream of YAML documents.
	PythonLoadAll = "load_all"
	// PythonUnsafeLoad is the unrestricted YAML loader.
	PythonUnsafeLoad = "unsafe_load"
	// PythonUnsafeLoadAll is its multi-document counterpart.
	PythonUnsafeLoadAll = "unsafe_load_all"
	// PythonFullLoad is the full YAML loader.
	PythonFullLoad = "full_load"
	// PythonFullLoadAll is its multi-document counterpart.
	PythonFullLoadAll = "full_load_all"
)

// PythonDeserializationRoot marks the final name of a deserialization operation.
type PythonDeserializationRoot struct{}

// PythonDeserializationRoots contributes final names to the Python function index.
var PythonDeserializationRoots = declare(lang.Python, tagDeserialization, map[string]PythonDeserializationRoot{
	PythonLoad:          {},
	PythonLoads:         {},
	"decode":            {},
	PythonLoadAll:       {},
	PythonUnsafeLoad:    {},
	PythonUnsafeLoadAll: {},
	PythonFullLoad:      {},
	PythonFullLoadAll:   {},
})

const (
	// PythonExecute is the method for a single SQL operation.
	PythonExecute = "execute"
	// PythonExecuteMany is the method for a repeated SQL operation.
	PythonExecuteMany = "executemany"
	// PythonExecuteScript is the script method checked separately for SQLite.
	PythonExecuteScript = "executescript"
	// PythonSQL is also a word in a possible SQL operation name.
	PythonSQL = "sql"
)

// PythonSQLRoot marks the final name of a database operation.
type PythonSQLRoot struct{}

// PythonSQLRoots contributes final names to the Python function index.
var PythonSQLRoots = declare(lang.Python, tagSQL, map[string]PythonSQLRoot{
	PythonExecute:       {},
	PythonExecuteMany:   {},
	PythonExecuteScript: {},
	PythonSQL:           {},
})

// PythonRender is the method on a bound file or template.
const PythonRender = "render"

// PythonPageRoot marks the final name of a rendered page or response operation.
type PythonPageRoot struct{}

// PythonPageRoots contributes final names to the Python function index.
var PythonPageRoots = declare(lang.Python, TagXSS, map[string]PythonPageRoot{
	PythonRender:      {},
	"render_template": {},
	"HTMLResponse":    {},
	"HttpResponse":    {},
	"Response":        {},
})

// PythonURLOpen is also a client method whose first argument is the URL.
const PythonURLOpen = "urlopen"

// PythonNetworkRoot marks the final name of a network operation.
type PythonNetworkRoot struct{}

// PythonNetworkRoots contributes final names to the Python function index.
var PythonNetworkRoots = declare(lang.Python, tagSSRF, map[string]PythonNetworkRoot{
	PythonURLOpen: {},
})

// PythonFrameworkInput identifies a framework call that reads request data.
type PythonFrameworkInput struct{}

const (
	// PythonFlaskRequestJSON reads the JSON request body.
	PythonFlaskRequestJSON = "flask.request.get_json"
)

var pythonFrameworkInputs = declare(lang.Python, tagInput, map[string]PythonFrameworkInput{
	PythonFlaskRequestJSON: {},
})

// PythonConnectionCall identifies a constructor that supplies a database driver.
type PythonConnectionCall struct{}

const (
	// PythonSQLiteConnect binds a connection to the sqlite3 driver.
	PythonSQLiteConnect = "sqlite3.connect"
	// PythonPsycopgConnect binds the psycopg driver separately from psycopg2.
	PythonPsycopgConnect = "psycopg.connect"
	// PythonPsycopg2Connect retains the psycopg2 driver name for later calls.
	PythonPsycopg2Connect = "psycopg2.connect"
	// PythonPyMySQLConnect binds a connection to the pymysql driver.
	PythonPyMySQLConnect = "pymysql.connect"
	// PythonMySQLConnectorConnect keeps both parts of the mysql.connector driver name.
	PythonMySQLConnectorConnect = "mysql.connector.connect"
)

var pythonConnectionCalls = declare(lang.Python, tagSQL, map[string]PythonConnectionCall{
	PythonSQLiteConnect:         {},
	PythonPsycopgConnect:        {},
	PythonPsycopg2Connect:       {},
	PythonPyMySQLConnect:        {},
	PythonMySQLConnectorConnect: {},
})

// PythonFileResponse identifies a call that serves a file.
type PythonFileResponse struct{}

const (
	// PythonFlaskSendFile takes the file as the first argument.
	PythonFlaskSendFile = "flask.send_file"
	// PythonFlaskSendFromDirectory takes a directory before the file name.
	PythonFlaskSendFromDirectory = "flask.send_from_directory"
	// PythonStarletteFileResponse serves a file without rendering HTML.
	PythonStarletteFileResponse = "starlette.responses.FileResponse"
	// PythonFastAPIFileResponse shares the file operand rule with Starlette.
	PythonFastAPIFileResponse = "fastapi.responses.FileResponse"
)

var pythonFileResponses = declare(lang.Python, TagPath, map[string]PythonFileResponse{
	PythonFlaskSendFile:          {},
	PythonFlaskSendFromDirectory: {},
	PythonStarletteFileResponse:  {},
	PythonFastAPIFileResponse:    {},
})

// PythonTemplateSource identifies a template or environment constructor.
type PythonTemplateSource struct{}

const (
	// PythonJinjaEnvironment is also the constructor recognized for file loaders.
	PythonJinjaEnvironment = "jinja2.Environment"
	// PythonJinjaModuleEnvironment binds an environment through the environment module.
	PythonJinjaModuleEnvironment = "jinja2.environment.Environment"
	// PythonJinjaSandboxedEnvironment binds an environment without assuming escaping.
	PythonJinjaSandboxedEnvironment = "jinja2.sandbox.SandboxedEnvironment"
	// PythonJinjaTemplate uses the autoescape option of the template itself.
	PythonJinjaTemplate = "jinja2.Template"
)

var pythonTemplateSources = declare(lang.Python, TagCode, map[string]PythonTemplateSource{
	PythonJinjaEnvironment:          {},
	PythonJinjaModuleEnvironment:    {},
	PythonJinjaSandboxedEnvironment: {},
	PythonJinjaTemplate:             {},
})

// PythonFrameworkOutput identifies a response, render, encoder or trusted wrapper.
type PythonFrameworkOutput struct{}

const (
	// PythonFlaskJSONify marks a JSON response even for a value containing markup.
	PythonFlaskJSONify = "flask.jsonify"
	// PythonFlaskRenderTemplate also selects the early return for named templates.
	PythonFlaskRenderTemplate = "flask.render_template"
	// PythonMarkupSafeEscape leaves values already marked as markup alone.
	PythonMarkupSafeEscape = "markupsafe.escape"
	// PythonHTMLEscape uses the quote option to distinguish text encoding.
	PythonHTMLEscape = "html.escape"
	// PythonMarkupSafeMarkup marks a value as trusted without escaping it.
	PythonMarkupSafeMarkup = "markupsafe.Markup"
	// PythonDjangoMarkSafe marks trusted content without encoding it.
	PythonDjangoMarkSafe = "django.utils.safestring.mark_safe"
	// PythonDjangoSafeString wraps text that the template treats as trusted.
	PythonDjangoSafeString = "django.utils.safestring.SafeString"
	// PythonDjangoSafeFilter selects the template filter that trusts its argument.
	PythonDjangoSafeFilter = "django.template.defaultfilters.safe"
	// PythonFastAPIHTMLResponse is also recognized in the route option.
	PythonFastAPIHTMLResponse = "fastapi.responses.HTMLResponse"
	// PythonStarletteHTMLResponse selects HTML at a call site only.
	PythonStarletteHTMLResponse = "starlette.responses.HTMLResponse"
	// PythonDjangoHTTPResponse defaults to HTML unless the content type says otherwise.
	PythonDjangoHTTPResponse = "django.http.HttpResponse"
	// PythonPyramidResponse uses the HTML default for an omitted content type.
	PythonPyramidResponse = "pyramid.response.Response"
	// PythonAioHTTPResponse requires an explicit HTML content type.
	PythonAioHTTPResponse = "aiohttp.web.Response"
	// PythonFastAPIJSONResponse keeps JSON distinct from the HTML response class.
	PythonFastAPIJSONResponse = "fastapi.responses.JSONResponse"
	// PythonStarletteJSONResponse returns JSON even when passed markup.
	PythonStarletteJSONResponse = "starlette.responses.JSONResponse"
)

var pythonFrameworkOutputs = declare(lang.Python, TagXSS, map[string]PythonFrameworkOutput{
	PythonFlaskJSONify:          {},
	PythonFlaskRenderTemplate:   {},
	PythonMarkupSafeEscape:      {},
	PythonHTMLEscape:            {},
	PythonMarkupSafeMarkup:      {},
	PythonDjangoMarkSafe:        {},
	PythonDjangoSafeString:      {},
	PythonDjangoSafeFilter:      {},
	PythonFastAPIHTMLResponse:   {},
	PythonStarletteHTMLResponse: {},
	PythonDjangoHTTPResponse:    {},
	PythonPyramidResponse:       {},
	PythonAioHTTPResponse:       {},
	PythonFastAPIJSONResponse:   {},
	PythonStarletteJSONResponse: {},
})

// PythonExitCall names a qualified call the Python reader treats as ending a path.
type PythonExitCall struct{}

// PythonExitCalls supplies the same membership to statement and import checks.
var PythonExitCalls = declare(lang.Python, tagControlFlow, map[string]PythonExitCall{
	"flask.abort":               {},
	"werkzeug.exceptions.abort": {},
	"sys.exit":                  {},
	"fastapi.HTTPException":     {},
})

// PythonCallback names a call the reader treats as invoking a supplied callable.
// The reader resolves imports and checks bindings before using a bare name.
type PythonCallback struct{}

// PythonCallbackMethod names an attribute checked before import resolution.
type PythonCallbackMethod struct{}

const (
	// PythonMap also belongs to the builtin list.
	PythonMap = "map"
	// PythonFilter also selects the WSGI operation that clears the raw flag.
	PythonFilter = "filter"
	// PythonSorted also retains argument parts in WSGI.
	PythonSorted = "sorted"
	// PythonMin also belongs to the builtin list.
	PythonMin = "min"
	// PythonMax also belongs to the builtin list.
	PythonMax = "max"
	// PythonIter also retains argument parts in WSGI.
	PythonIter = "iter"
	// PythonIsInstance also selects the builtin in the log content check.
	PythonIsInstance = "isinstance"
	// PythonCallable also belongs to the builtin list.
	PythonCallable = "callable"
	// PythonThread also selects the constructor whose target the reader follows.
	PythonThread = "threading.Thread"
	// PythonSort also counts as a mutation of the receiver.
	PythonSort = "sort"
)

// PythonCallbacks holds the names accepted after resolution or on the fallback path.
var PythonCallbacks = declare(lang.Python, tagCallback, map[string]PythonCallback{
	PythonMap: {}, PythonFilter: {}, PythonSorted: {}, PythonMin: {}, PythonMax: {},
	PythonIter: {}, PythonIsInstance: {}, PythonCallable: {},
	"functools.reduce": {}, "functools.cmp_to_key": {}, "functools.wraps": {}, "functools.update_wrapper": {},
	"itertools.groupby": {}, "re.sub": {}, "re.subn": {}, "heapq.nlargest": {}, "heapq.nsmallest": {},
	PythonThread: {}, "threading.Timer": {}, "multiprocessing.Process": {},
	"asyncio.to_thread": {}, "atexit.register": {}, "signal.signal": {},
})

// PythonCallbackMethods holds only the attribute names, regardless of receiver.
var PythonCallbackMethods = declare(lang.Python, tagCallback, map[string]PythonCallbackMethod{
	PythonSort: {},
})

// These keys also serve the narrower comparisons in the Python reader.
const (
	PythonLogCritical  = "critical"
	PythonLogDebug     = "debug"
	PythonLogError     = "error"
	PythonLogException = "exception"
	PythonLogInfo      = "info"
	PythonLogAtLevel   = "log"
	PythonLogWarn      = "warn"
	PythonLogWarning   = "warning"

	PythonLoggingLog       = "logging." + PythonLogAtLevel
	PythonLoggingException = "logging." + PythonLogException
)

// PythonLogMethod marks the package methods also accepted by the standard logger.
type PythonLogMethod struct {
	Standard bool
}

// PythonLogMethods contains every package logger write, including the four
// methods outside the standard set. Other methods can continue a chain.
var PythonLogMethods = declare(lang.Python, tagLogging, map[string]PythonLogMethod{
	PythonLogCritical:  {Standard: true},
	PythonLogDebug:     {Standard: true},
	PythonLogError:     {Standard: true},
	PythonLogException: {Standard: true},
	"fatal":            {},
	PythonLogInfo:      {Standard: true},
	PythonLogAtLevel:   {Standard: true},
	"notice":           {},
	"success":          {},
	"trace":            {},
	PythonLogWarn:      {Standard: true},
	PythonLogWarning:   {Standard: true},
})

// PythonHTTPVerb is a verb's zero-based position in the search for class handlers.
type PythonHTTPVerb uint8

// PythonHTTPVerbs lists the recognized uppercase verbs. Flask-RESTX resource
// methods use the same names in declaration order.
var PythonHTTPVerbs = declare(lang.Python, tagEntry, map[string]PythonHTTPVerb{
	"GET":     0,
	"POST":    1,
	"PUT":     2,
	"PATCH":   3,
	"DELETE":  4,
	"HEAD":    5,
	"OPTIONS": 6,
})

// PythonRouteSelector names a Python route registration attribute.
// The static and generated walks decide which forms apply at each site.
type PythonRouteSelector struct{}

const (
	// PythonRouteGet selects a GET handler.
	PythonRouteGet = "get"
	// PythonRoutePost selects a POST handler.
	PythonRoutePost = "post"
	// PythonRoutePut selects a PUT handler.
	PythonRoutePut = "put"
	// PythonRoutePatch selects a PATCH handler.
	PythonRoutePatch = "patch"
	// PythonRouteDelete selects a DELETE handler.
	PythonRouteDelete = "delete"
	// PythonRouteOptions selects an OPTIONS handler.
	PythonRouteOptions = "options"
	// PythonRouteHead selects a HEAD handler.
	PythonRouteHead = "head"
	// PythonRouteDecorator takes explicit methods or defaults to GET.
	PythonRouteDecorator = "route"
	// PythonRouteAddURLRule can register a handler in the third positional slot.
	PythonRouteAddURLRule = "add_url_rule"
)

var pythonRouteSelectors = declare(lang.Python, tagEntry, map[string]PythonRouteSelector{
	PythonRouteGet: {}, PythonRoutePost: {}, PythonRoutePut: {},
	PythonRoutePatch: {}, PythonRouteDelete: {}, PythonRouteOptions: {}, PythonRouteHead: {},
	PythonRouteDecorator: {}, PythonRouteAddURLRule: {},
})

// PythonURLPattern names a call whose first argument is a URL pattern.
type PythonURLPattern struct{}

const (
	// PythonDjangoPath identifies a route built from a path expression.
	PythonDjangoPath = "django.urls.path"
	// PythonDjangoRePath identifies a route built from a regular expression.
	PythonDjangoRePath = "django.urls.re_path"
	// PythonDjangoURL identifies the older regular expression constructor.
	PythonDjangoURL = "django.conf.urls.url"
)

// PythonURLPatterns identifies calls that can take a relative path.
var PythonURLPatterns = declare(lang.Python, tagEntry, map[string]PythonURLPattern{
	PythonDjangoPath:   {},
	PythonDjangoRePath: {},
	PythonDjangoURL:    {},
})

// PythonURLInclude names a call that mounts a collection of URL patterns.
type PythonURLInclude struct{}

// PythonURLIncludes identifies included route lists and modules.
var PythonURLIncludes = declare(lang.Python, tagEntry, map[string]PythonURLInclude{
	"django.urls.include":      {},
	"django.conf.urls.include": {},
})

// PythonLogOption names a keyword that controls the call and is omitted from logged fields.
type PythonLogOption struct{}

// PythonLogExcInfo also selects the exception argument for the traceback check.
const PythonLogExcInfo = "exc_info"

// PythonLogOptions lists the exact option names for Python logging calls.
var PythonLogOptions = declare(lang.Python, tagLogging, map[string]PythonLogOption{
	PythonLogExcInfo: {},
	"stack_info":     {},
	"stacklevel":     {},
})

// PythonStaticMethod names the decorator that suppresses automatic receiver binding.
const PythonStaticMethod = "staticmethod"

// PythonClassMethod names the decorator that binds the class as the receiver.
const PythonClassMethod = "classmethod"

// PythonABC names the module checked for decorators and plain bases.
const PythonABC = "abc"

// PythonTyping names the module checked for decorators and plain bases.
const PythonTyping = "typing"

// PythonContextlib names a module checked for decorators alone.
const PythonContextlib = "contextlib"

const pythonDataclasses = "dataclasses"

// PythonKeepingMark names a decorator under which the reader can follow the original code.
type PythonKeepingMark struct{}

// PythonKeepingMarks lists the exact decorator names checked both before and after qualification.
var PythonKeepingMarks = declare(lang.Python, tagNameResolution, map[string]PythonKeepingMark{
	PythonStaticMethod:         {},
	PythonClassMethod:          {},
	"functools.cache":          {},
	"functools.lru_cache":      {},
	"functools.total_ordering": {},
})

// PythonKeepingModule names a top-level module whose decorators let the reader follow the original code.
type PythonKeepingModule struct{}

// PythonKeepingModules lists the exact module names checked for decorators.
var PythonKeepingModules = declare(lang.Python, tagNameResolution, map[string]PythonKeepingModule{
	PythonABC:         {},
	PythonTyping:      {},
	PythonContextlib:  {},
	pythonDataclasses: {},
})

// PythonPlainBaseModule names a top-level module whose ordinary bases supply no methods to follow.
type PythonPlainBaseModule struct{}

// PythonPlainBaseModules lists the exact module names checked for base classes.
var PythonPlainBaseModules = declare(lang.Python, tagNameResolution, map[string]PythonPlainBaseModule{
	PythonABC:         {},
	PythonTyping:      {},
	"enum":            {},
	pythonDataclasses: {},
})

// PythonRegexFlag is the letter the reader appends for one regular expression option.
type PythonRegexFlag string

// PythonRegexFlags maps each written flag name to its letter before any flags are combined.
var PythonRegexFlags = declare(lang.Python, tagSetting, map[string]PythonRegexFlag{
	"re.I":          "i",
	"re.IGNORECASE": "i",
	"re.X":          "x",
	"re.VERBOSE":    "x",
	"re.A":          "a",
	"re.ASCII":      "a",
	"re.S":          "s",
	"re.DOTALL":     "s",
	"re.M":          "m",
	"re.MULTILINE":  "m",
})

// PythonClientModule names a Python module root treated as an HTTP client library.
type PythonClientModule struct{}

// PythonClientModules identifies client roots for route and request name resolution.
var PythonClientModules = declare(lang.Python, tagClientModule, map[string]PythonClientModule{
	"requests": {}, "httpx": {}, "urllib": {}, "urllib3": {},
})

// These roots also occur in qualified names and narrower checks in the Python reader.
const (
	// PythonOS names the module shared by environment and file operations.
	PythonOS = "os"
	// PythonIO names the module that provides io.open and stream constructors.
	PythonIO = "io"
	// PythonShutil names the module for file copies and moves.
	PythonShutil = "shutil"
	// PythonPathlib names the module that provides the Path class.
	PythonPathlib = "pathlib"
	// PythonPosixpath names the module used for POSIX path operations.
	PythonPosixpath = "posixpath"
	// PythonGlob names the module in glob.glob. The second glob is a member.
	PythonGlob = "glob"
	// PythonSubprocess names the module prefix checked in call summaries.
	PythonSubprocess = "subprocess"
	// PythonRE names the module that provides match, fullmatch and search.
	PythonRE = "re"
	// PythonFunctools names the module that provides the singledispatch decorator.
	PythonFunctools = "functools"
	// PythonLogging names the module checked separately from logger instances.
	PythonLogging = "logging"
	// PythonPrint names the builtin whose binding the reader checks separately.
	PythonPrint = "print"
)

// PythonLanguageRoot names a builtin or standard library root excluded from framework matching.
type PythonLanguageRoot struct{}

// PythonLanguageRoots lists the first components used by the general route and request readers.
var PythonLanguageRoots = declare(lang.Python, tagLanguageRoot, map[string]PythonLanguageRoot{
	PythonOS: {}, PythonIO: {}, PythonShutil: {}, PythonPathlib: {},
	PythonPosixpath: {}, PythonGlob: {}, PythonSubprocess: {}, PythonRE: {},
	PythonFunctools: {}, "threading": {}, PythonLogging: {}, "tempfile": {},
	PythonOpen: {}, PythonPrint: {},
})

const (
	// PythonAppend adds one element to a list.
	PythonAppend = "append"
	// PythonExtend adds the elements of an iterable.
	PythonExtend = "extend"
	// PythonInsert takes the position before the element.
	PythonInsert = "insert"
	// PythonPop also selects a part in the WSGI reader.
	PythonPop = "pop"
	// PythonClear also invalidates a static collection.
	PythonClear = "clear"
	// PythonUpdate also invalidates a static collection.
	PythonUpdate = "update"
	// PythonSetDefault can supply a missing dictionary value.
	PythonSetDefault = "setdefault"
	// PythonRemove names the collection method.
	PythonRemove = "remove"
)

// PythonReceiverWrite marks a method that can change a constant collection.
type PythonReceiverWrite struct{}

// PythonReceiverWrites tests the method name after the reader matches the receiver.
var PythonReceiverWrites = declare(lang.Python, tagReceiverWrite, map[string]PythonReceiverWrite{
	"add": {}, PythonUpdate: {}, PythonAppend: {}, PythonExtend: {}, PythonInsert: {},
	PythonPop: {}, PythonRemove: {}, "discard": {}, PythonClear: {}, PythonSetDefault: {},
})

// PythonStoredArgument identifies the value that a list method stores.
type PythonStoredArgument struct {
	Index int // Zero-based argument position. Zero is a valid result.
}

// PythonStoredArguments selects an argument independently of the constant collection check.
var PythonStoredArguments = declare(lang.Python, tagReceiverWrite, map[string]PythonStoredArgument{
	PythonAppend: {Index: 0}, PythonExtend: {Index: 0}, PythonInsert: {Index: 1},
})
