package analysispacks

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// The modules of Node whose calls the reader of JavaScript and TypeScript knows, by the
// name that a record shows: "child_process.exec", "fs.readFile", "fs/promises.readFile".
const (
	NodeChildProcess = "child_process"
	NodeFS           = "fs"
	NodeFSPromises   = "fs/promises"
)

// NodeCommandModule is a spelling under which a file loads the module child_process.
type NodeCommandModule struct{}

// NodeCommandModules are the spellings of child_process in an import or a require.
var NodeCommandModules = declare(lang.JavaScript, TagCommand, map[string]NodeCommandModule{
	"child_process":      {},
	"node:child_process": {},
})

// NodeCommandCall is what the reader holds for a function of child_process.
type NodeCommandCall struct {
	Contract string // the operation contract
	Shell    bool   // the first argument is always the text of a shell command
}

// NodeCommandCalls are the functions of child_process that start a process, by the name of
// the member. A name makes a record only when the reader also bound the call to the module.
// sensitiveMiddlewareCallees takes the names alone, as a member of anything.
var NodeCommandCalls = declare(lang.JavaScript, TagCommand, map[string]NodeCommandCall{
	"exec":         {Contract: NodeShellContract, Shell: true},
	"execSync":     {Contract: NodeShellContract, Shell: true},
	"execFile":     {Contract: NodeArgvContract},
	"execFileSync": {Contract: NodeArgvContract},
	"spawn":        {Contract: NodeArgvContract},
	"spawnSync":    {Contract: NodeArgvContract},
})

const (
	// NodePathBasename also selects the filename extraction in upload callbacks.
	NodePathBasename = "basename"
	// NodePathExtname also occurs in the extension call pattern.
	NodePathExtname = "extname"
	// NodePathIsAbsolute also occurs in the condition pattern.
	NodePathIsAbsolute = "isAbsolute"
)

// NodePathOperation marks a member the reader treats as a path transformation.
type NodePathOperation struct{}

// NodePathOperations lists member names. The reader verifies the module and binding.
var NodePathOperations = declare(lang.JavaScript, TagPath, map[string]NodePathOperation{
	JSJoin:             {},
	PathResolveName:    {},
	"normalize":        {},
	NodePathBasename:   {},
	"dirname":          {},
	NodePathExtname:    {},
	"relative":         {},
	NodePathIsAbsolute: {},
})

// NodeFSModule is a spelling under which a file loads the module fs or its promises object.
type NodeFSModule struct {
	// Promises: the module is the promises object of fs, as "fs/promises".
	Promises bool
	// ServerOnly: a module of a Next.js project that imports this spelling is one that only a
	// server can load (serverOnlyReason).
	ServerOnly bool
}

// NodeFSModules are the spellings of fs in an import or a require. "node:fs/promises" is not
// ServerOnly, on purpose: serverOnlyReason did not list it before the move, although Node loads
// the same module as for "fs/promises". It is recorded for a later repair.
var NodeFSModules = declare(lang.JavaScript, TagPath, map[string]NodeFSModule{
	"fs":               {ServerOnly: true},
	"node:fs":          {ServerOnly: true},
	"fs/promises":      {Promises: true, ServerOnly: true},
	"node:fs/promises": {Promises: true},
})

// NodeFSContent says whether a call gives the whole content of a file, and how.
type NodeFSContent int

const (
	// NodeFSContentNone: the call gives no content, or not the whole of it.
	NodeFSContentNone NodeFSContent = iota
	// NodeFSContentLater: the content comes to a callback or a promise, as with readFile.
	NodeFSContentLater
	// NodeFSContentReturned: the content is the result of the call, as with readFileSync.
	NodeFSContentReturned
)

// NodeFSCall is what the reader holds for a function of fs. The first argument is always
// the path.
type NodeFSCall struct {
	Role string // read, write or delete
	// Write: the second argument is the data that is written.
	Write bool
	// Promises: the promises object of fs has the function too.
	Promises bool
	// DualPath: the second argument is a path of its own, as in copyFile and rename.
	DualPath bool
	// Content: the call gives the whole content of the file.
	Content NodeFSContent
}

// NodeFSCalls are the functions of fs that read, write or delete a file, by the name of the
// member. A name makes a record only when the reader also bound the call to the module.
var NodeFSCalls = declare(lang.JavaScript, TagPath, map[string]NodeFSCall{
	"readFile":          {Role: "read", Promises: true, Content: NodeFSContentLater},
	"readFileSync":      {Role: "read", Content: NodeFSContentReturned},
	"writeFile":         {Role: "write", Write: true, Promises: true},
	"writeFileSync":     {Role: "write", Write: true},
	"appendFile":        {Role: "write", Write: true, Promises: true},
	"appendFileSync":    {Role: "write", Write: true},
	"createReadStream":  {Role: "read"},
	"createWriteStream": {Role: "write"},
	"unlink":            {Role: "delete", Promises: true},
	"unlinkSync":        {Role: "delete"},
	"rm":                {Role: "delete", Promises: true},
	"rmSync":            {Role: "delete"},
	"open":              {Role: "read", Promises: true},
	"openSync":          {Role: "read"},
	"copyFile":          {Role: "write", Promises: true, DualPath: true},
	"copyFileSync":      {Role: "write", DualPath: true},
	"rename":            {Role: "write", Promises: true, DualPath: true},
	"renameSync":        {Role: "write", DualPath: true},
	// Directory listing and metadata reads disclose names, sizes and times.
	"readdir":     {Role: "read", Promises: true},
	"readdirSync": {Role: "read"},
	"stat":        {Role: "read", Promises: true},
	"statSync":    {Role: "read"},
	"lstat":       {Role: "read", Promises: true},
	"lstatSync":   {Role: "read"},
})

// The two packages whose declared version the reader asks for a published bypass
// (sanitizerAdvisories of the reader). Each is the name of a row of NodeOutputLibraries.
const (
	NodeMarked       = "marked"
	NodeSanitizeHTML = "sanitize-html"
)

// NodeOutputLibrary is what the reader holds for a package whose call changes a value on its
// way to a page.
type NodeOutputLibrary struct {
	// Itself: a direct call counts of any name that the file imports from the module. That is
	// the default import, as in escapeHtml(value), and also every named import, whichever
	// member it is.
	Itself bool
	// Methods: the members whose call counts, as in he.encode(value). After a named import of
	// one, a call of any member of it counts too, as in encode.other(value).
	Methods []string
	// Mode: what the reader takes the call to do. The reader makes the protection of a path
	// from it and from the place of the output (dependencyProtection).
	Mode string
}

// NodeOutputLibraries are the packages whose call on a path to a page the reader knows, by
// the name of the module: those that encode or sanitize, and marked, which makes markup from
// text and protects nothing. The reader binds the call to the import and takes the rest from
// the row. No row is checked against its package.
//
// Only the row of marked is written here. The other rows are the rows of the protection-form
// catalog that name a library (protection_forms_xss.go). The catalog stays the one source of
// those names: it also holds the repair text of each, and a page of the user documentation
// prints it with its digest.
var NodeOutputLibraries = declare(lang.JavaScript, TagXSS, func() map[string]NodeOutputLibrary {
	rows := map[string]NodeOutputLibrary{
		// Rich-HTML conversion, never a protection; kept out of the catalog.
		NodeMarked: {Itself: true, Methods: []string{"parse"}, Mode: "markdown"},
	}
	for _, p := range protectionForms {
		if p.Basis == ProtectionRecognized && p.Library != "" && slices.Contains(p.Kinds, xssKind) {
			// A row of the catalog without methods accepts only a direct call of the binding.
			rows[p.Library] = NodeOutputLibrary{Itself: len(p.Methods) == 0, Methods: p.Methods, Mode: p.mode}
		}
	}
	return rows
}())

// NodeUnescapedMarkup is a class whose content an escaping page of Handlebars writes as it is.
type NodeUnescapedMarkup struct {
	// Class: the names after the binding of the module, as in new m.handlebars.SafeString(v).
	Class []string
}

// NodeUnescapedMarkups are the classes of markup that Handlebars does not escape, by the
// name of the module. A value of one makes the path raw. It never protects.
var NodeUnescapedMarkups = declare(lang.JavaScript, TagXSS, map[string]NodeUnescapedMarkup{
	"handlebars": {Class: []string{"SafeString"}},
	"hbs":        {Class: []string{"handlebars", "SafeString"}},
})

// NodePageCompiler is what the reader holds for an engine whose call makes a page from the
// source of a template.
type NodePageCompiler struct {
	Methods []string // the members whose first argument is the source
}

// NodePageCompilers are the engines whose compiled template the reader follows to the page
// that it gives, by the name of the module (templateCall of the reader). A request value in
// the source is an XSS record at the place "template_code".
var NodePageCompilers = declare(lang.JavaScript, TagXSS, map[string]NodePageCompiler{
	"pug":        {Methods: []string{"compile", "render"}},
	"ejs":        {Methods: []string{"compile", "render"}},
	"handlebars": {Methods: []string{"compile", "render"}},
})

// NodeViewEngine is what the reader holds for a package that Express is given as the engine
// of the pages of an extension, as in app.engine('ejs', ejs.__express) with ejs bound by an
// import or a require. A require written in the call itself is not bound.
type NodeViewEngine struct {
	Extension string // the extension whose pages the reader reads as pages of this engine
	// Methods: the members that are the engine. The reader compares the last name only, so
	// ejs.other.renderFile counts too.
	Methods []string
	// Itself: any name that the file imports from the module is the engine when it is given
	// with no member: the default import, and also every named import.
	Itself bool
}

// NodeViewEngines are the engines that leave the reader's reading of a page as it is, by the
// name of the module. With any other engine for the extension the record is unknown.
var NodeViewEngines = declare(lang.JavaScript, TagXSS, map[string]NodeViewEngine{
	"ejs":        {Extension: "ejs", Methods: []string{"__express", "renderFile"}},
	"ejs-locals": {Extension: "ejs", Itself: true},
	"hbs":        {Extension: "hbs", Methods: []string{"__express"}},
	"pug":        {Extension: "pug", Methods: []string{"renderFile"}},
})

// NodeTemplateEngine is what the reader holds for an engine that compiles the source of a
// template.
type NodeTemplateEngine struct {
	Methods []string // the members whose first argument is compiled as the source of a template
	// Itself: the module is the function, as lodash.template is. Only the default and the
	// namespace import count.
	Itself bool
}

// NodeTemplateEngines are the engines whose call makes a record of a template source, by the
// name of the module. The record shows the module and the member, as "ejs.render", or the
// module alone where the call is of the binding itself.
var NodeTemplateEngines = declare(lang.JavaScript, TagCode, map[string]NodeTemplateEngine{
	"ejs":             {Methods: []string{"render", "compile"}},
	"handlebars":      {Methods: []string{"compile"}},
	"pug":             {Methods: []string{"render", "compile"}},
	"nunjucks":        {Methods: []string{"renderString"}},
	"lodash":          {Methods: []string{"template"}},
	"underscore":      {Methods: []string{"template"}},
	"lodash.template": {Methods: []string{"default"}, Itself: true},
})

// The call index, summary walker and page reader use the same spellings.
// Each checks a different set of names.
const (
	JSJSON    = "JSON"
	JSMath    = "Math"
	JSDate    = "Date"
	JSNumber  = "Number"
	JSString  = "String"
	JSObject  = "Object"
	JSArray   = "Array"
	JSBoolean = "Boolean"
)

// JSBuiltinObject names a candidate global receiver for a method call.
type JSBuiltinObject struct{}

// JSBuiltinObjects supplies the names. The reader still checks local
// definitions, imports, shadowing and writes before resolving a call.
var JSBuiltinObjects = declare(lang.JavaScript, tagNameResolution, map[string]JSBuiltinObject{
	JSJSON: {}, JSMath: {}, JSDate: {}, JSNumber: {},
	JSString: {}, JSObject: {}, JSArray: {},
})

// JSSummaryGlobal names a global a callable summary may read as a constant.
type JSSummaryGlobal struct{}

// JSSummaryGlobals supplies candidates. The reader checks bindings and
// writes. A call on one of these objects still needs its own rule.
var JSSummaryGlobals = declare(lang.JavaScript, tagLanguageGlobal, map[string]JSSummaryGlobal{
	JSMath: {}, JSJSON: {}, JSNumber: {}, JSString: {}, JSBoolean: {},
	JSArray: {}, JSObject: {}, JSDate: {}, "Infinity": {}, "NaN": {},
})

// These names also occur in other readers. In particular, the Map
// constructor has a different name from the array method map.
const (
	JSBuffer             = "Buffer"
	JSMapConstructor     = "Map"
	JSReflect            = "Reflect"
	JSRegExp             = "RegExp"
	JSSetConstructor     = "Set"
	JSURL                = "URL"
	JSURLSearchParams    = "URLSearchParams"
	JSConsole            = "console"
	JSEncodeURI          = "encodeURI"
	JSEncodeURIComponent = "encodeURIComponent"
	JSFetch              = "fetch"
	JSParseFloat         = "parseFloat"
	JSParseInt           = "parseInt"
	JSRequire            = "require"
)

// JSPageGlobal names a global that can supply a page name.
type JSPageGlobal struct{}

// JSPageGlobals lists candidates for the page reader. Imports and
// local bindings still determine what a name means at a call.
var JSPageGlobals = declare(lang.JavaScript, tagLanguageGlobal, map[string]JSPageGlobal{
	JSJSON: {}, JSObject: {}, JSArray: {}, JSString: {},
	JSNumber: {}, JSMath: {}, JSPromise: {}, JSConsole: {},
	NodeProcess: {}, JSBuffer: {}, JSURL: {}, JSURLSearchParams: {},
	JSDate: {}, JSRegExp: {}, JSMapConstructor: {}, JSSetConstructor: {},
	"WeakMap": {}, JSReflect: {}, "Symbol": {}, "Error": {},
	"Intl": {}, "BigInt": {}, JSEncodeURIComponent: {}, JSEncodeURI: {},
	"escape": {}, JSRequire: {}, JSFetch: {}, JSSetTimeout: {},
	JSParseInt: {}, JSParseFloat: {}, JSBoolean: {}, "structuredClone": {},
})

// These receiver labels must match the JavaScript call index exactly.
const (
	jsOS           = "module:os"
	jsConfig       = "module:config"
	jsJSON         = "builtin:" + JSJSON
	jsMath         = "builtin:" + JSMath
	jsDate         = "builtin:" + JSDate
	jsDateInstance = "builtin:" + JSDate + "#instance"

	// JSModelReceiver is the existing index label shared by Sequelize and Mongoose models.
	JSModelReceiver = "sequelize_model"
	// JSConfigGet is the getter also used when reading a configuration key.
	JSConfigGet = "get"
	// JSMathRandom is the Math method also matched when checking for a fresh random value.
	JSMathRandom = "random"
)

// JSIndependentResult names the required receiver of a method that reads
// no request source of its own. The reader still evaluates arguments.
type JSIndependentResult struct {
	// Receiver distinguishes a bound method from an unrelated call of the same name.
	Receiver string
}

// JSIndependentResults is keyed by method because each method belongs to
// just one receiver here. Compare the resolved receiver on every hit. A
// second receiver for a method would require a different key.
var JSIndependentResults = declare(lang.JavaScript, tagIndependentResult, map[string]JSIndependentResult{
	"hostname":          {Receiver: jsOS},
	"type":              {Receiver: jsOS},
	"release":           {Receiver: jsOS},
	"platform":          {Receiver: jsOS},
	"arch":              {Receiver: jsOS},
	"cpus":              {Receiver: jsOS},
	"totalmem":          {Receiver: jsOS},
	"freemem":           {Receiver: jsOS},
	"uptime":            {Receiver: jsOS},
	"homedir":           {Receiver: jsOS},
	"tmpdir":            {Receiver: jsOS},
	"endianness":        {Receiver: jsOS},
	"loadavg":           {Receiver: jsOS},
	"networkInterfaces": {Receiver: jsOS},
	"userInfo":          {Receiver: jsOS},

	JSConfigGet: {Receiver: jsConfig},
	"has":       {Receiver: jsConfig},

	"stringify": {Receiver: jsJSON},

	"abs":        {Receiver: jsMath},
	"ceil":       {Receiver: jsMath},
	"floor":      {Receiver: jsMath},
	"round":      {Receiver: jsMath},
	"trunc":      {Receiver: jsMath},
	"max":        {Receiver: jsMath},
	"min":        {Receiver: jsMath},
	"pow":        {Receiver: jsMath},
	JSMathRandom: {Receiver: jsMath},
	"sqrt":       {Receiver: jsMath},
	"sign":       {Receiver: jsMath},
	"log":        {Receiver: jsMath},
	"exp":        {Receiver: jsMath},

	"now": {Receiver: jsDate},
	"UTC": {Receiver: jsDate},

	"toISOString":        {Receiver: jsDateInstance},
	"toString":           {Receiver: jsDateInstance},
	"toJSON":             {Receiver: jsDateInstance},
	"toDateString":       {Receiver: jsDateInstance},
	"toTimeString":       {Receiver: jsDateInstance},
	"toLocaleString":     {Receiver: jsDateInstance},
	"toLocaleDateString": {Receiver: jsDateInstance},
	"toLocaleTimeString": {Receiver: jsDateInstance},
	"toUTCString":        {Receiver: jsDateInstance},
	"getTime":            {Receiver: jsDateInstance},
	"valueOf":            {Receiver: jsDateInstance},
	"getFullYear":        {Receiver: jsDateInstance},
	"getMonth":           {Receiver: jsDateInstance},
	"getDate":            {Receiver: jsDateInstance},
	"getDay":             {Receiver: jsDateInstance},
	"getHours":           {Receiver: jsDateInstance},
	"getMinutes":         {Receiver: jsDateInstance},
	"getSeconds":         {Receiver: jsDateInstance},
	"getMilliseconds":    {Receiver: jsDateInstance},

	"count": {Receiver: JSModelReceiver},
})

// These finder spellings recur in readers that make different decisions
// about the model, arguments and result.
const (
	// JSFind is shared by account lookups, collection reads and callbacks.
	JSFind = "find"
	// JSFindOne is shared by both model readers and the Sequelize suffix check.
	JSFindOne = "findOne"
	// JSFindAll is the plural lookup in the Sequelize and account lists.
	JSFindAll = "findAll"
	// JSFindByID selects the primary key of a Mongoose model.
	JSFindByID = "findById"
	// JSFindByPK selects the primary key of a Sequelize model.
	JSFindByPK = "findByPk"
)

// JSModelRead keeps each model's membership separate. A name cannot
// establish which model received the call.
type JSModelRead struct {
	// Sequelize includes the where form and the separate primary key form.
	Sequelize bool
	// Mongoose includes the argument object and the separate ID form.
	Mongoose bool
	// PrimaryKey means the first argument itself is the key.
	PrimaryKey bool
}

// JSModelReads lists the methods the reader checks on an owned model.
var JSModelReads = declare(lang.JavaScript, tagAuthorization, map[string]JSModelRead{
	JSFindOne:  {Sequelize: true, Mongoose: true},
	JSFindAll:  {Sequelize: true},
	JSFindByPK: {Sequelize: true, PrimaryKey: true},
	JSFindByID: {Mongoose: true, PrimaryKey: true},
})

// JSAccountFinder marks a name considered before checking the lookup criteria.
type JSAccountFinder struct{}

// JSAccountFinders includes find but excludes findById. Its callers
// still require a bound model and a natural key.
var JSAccountFinders = declare(lang.JavaScript, accountFamilyName, map[string]JSAccountFinder{
	JSFindOne: {}, JSFindAll: {}, JSFindByPK: {}, JSFind: {},
})

// JSSequelizeFinderSuffix marks a dotted suffix of a callee expression.
type JSSequelizeFinderSuffix struct{}

// JSSequelizeFinderSuffixes retains the leading dot so a bare name misses.
var JSSequelizeFinderSuffixes = declare(lang.JavaScript, tagSQL, map[string]JSSequelizeFinderSuffix{
	"." + JSFindAll:    {},
	"." + JSFindOne:    {},
	".findAndCountAll": {},
	".count":           {},
	".findOrCreate":    {},
})

// JSStorePackage pairs the two values the reader uses for one database client.
type JSStorePackage struct {
	// Kind identifies the records associated with this package.
	Kind string
	// Contract names the API model for a matching binding.
	Contract string
}

// JSStorePackages maps exact import paths to the client's kind and contract.
// The reader still has to trace the receiver to the import.
var JSStorePackages = declare(lang.JavaScript, tagNoSQL, map[string]JSStorePackage{
	"mongodb": {Kind: "nosql_query_candidate", Contract: MongoDBDocumentContract},
})

// The storage reader shares these Prisma spellings with two tables.
// It still decides separately which calls read or write a model.
const (
	// JSPrismaQueryRawUnsafe is the raw query method on a client.
	JSPrismaQueryRawUnsafe = "$queryRawUnsafe"
	// JSPrismaExecuteRawUnsafe is the raw execution method on a client.
	JSPrismaExecuteRawUnsafe = "$executeRawUnsafe"
	// JSPrismaFindUnique names a lookup by a unique key.
	JSPrismaFindUnique = "findUnique"
	// JSPrismaFindUniqueOrThrow names the throwing form of a unique lookup.
	JSPrismaFindUniqueOrThrow = "findUniqueOrThrow"
	// JSPrismaFindFirst names a lookup of the first matching record.
	JSPrismaFindFirst = "findFirst"
	// JSPrismaFindFirstOrThrow names the throwing form of a first lookup.
	JSPrismaFindFirstOrThrow = "findFirstOrThrow"
	// JSPrismaFindMany names a lookup returning a collection.
	JSPrismaFindMany = "findMany"
	// JSPrismaUpdate is the single record method, distinct from an upsert field.
	JSPrismaUpdate = "update"
	// JSPrismaUpdateMany names the bulk update method.
	JSPrismaUpdateMany = "updateMany"
	// JSPrismaUpsert names the method with separate create and update fields.
	JSPrismaUpsert = "upsert"
)

// JSPrismaRawMethod marks a method taking SQL text on a Prisma client.
type JSPrismaRawMethod struct{}

// JSPrismaRawMethods lists the two client methods considered before binding.
var JSPrismaRawMethods = declare(lang.JavaScript, tagSQL, map[string]JSPrismaRawMethod{
	JSPrismaQueryRawUnsafe:   {},
	JSPrismaExecuteRawUnsafe: {},
})

// JSPrismaFilterMethod marks a method for which the reader checks a where object.
type JSPrismaFilterMethod struct{}

// JSPrismaFilterMethods lists model methods. Membership alone establishes
// neither a client binding nor the presence of a filter.
var JSPrismaFilterMethods = declare(lang.JavaScript, tagNoSQL, map[string]JSPrismaFilterMethod{
	JSPrismaFindUnique:        {},
	JSPrismaFindUniqueOrThrow: {},
	JSPrismaFindFirst:         {},
	JSPrismaFindFirstOrThrow:  {},
	JSPrismaFindMany:          {},
	"count":                   {},
	JSPrismaUpdate:            {},
	JSPrismaUpdateMany:        {},
	"delete":                  {},
	"deleteMany":              {},
	JSPrismaUpsert:            {},
	"aggregate":               {},
	"groupBy":                 {},
})

// These method names also occur in readers that check individual calls.
// A shared name does not imply a shared set of receivers.
const (
	// JSModelUpdate names an update on a model, instance or collection.
	JSModelUpdate = "update"
	// JSModelRemove names a collection removal.
	JSModelRemove = "remove"
	// JSModelIncrement names an increase to a model field.
	JSModelIncrement = "increment"
	// JSModelDecrement names a decrease to a model field.
	JSModelDecrement = "decrement"
	// JSModelSave names a save on a model instance.
	JSModelSave = "save"
	// JSModelUpdateOne names a single document update.
	JSModelUpdateOne = "updateOne"
	// JSModelUpdateMany names a multiple document update.
	JSModelUpdateMany = "updateMany"
)

// JSModelWrite gives the operation label for each receiver.
// An empty field means the method is absent for that receiver.
type JSModelWrite struct {
	// Static is the operation on a Sequelize model.
	Static string
	// Instance is the operation on a returned model instance.
	Instance string
	// Collection is the operation on a document collection.
	Collection string
}

// JSModelWrites lists write operations by method. The reader binds the receiver.
var JSModelWrites = declare(lang.JavaScript, tagAuthorization, map[string]JSModelWrite{
	JSModelUpdate:    {Static: "update", Instance: "update", Collection: "update"},
	"destroy":        {Static: "delete", Instance: "delete"},
	JSModelIncrement: {Static: "update"},
	JSModelDecrement: {Static: "update"},
	JSModelSave:      {Instance: "update"},
	JSModelRemove:    {Collection: "delete"},
})

// JSDocumentUpdate marks a method that can take an update pipeline.
type JSDocumentUpdate struct{}

// JSDocumentUpdates lists methods whose second argument can be a pipeline.
var JSDocumentUpdates = declare(lang.JavaScript, tagNoSQL, map[string]JSDocumentUpdate{
	JSModelUpdateOne:   {},
	JSModelUpdateMany:  {},
	"findOneAndUpdate": {},
	JSModelUpdate:      {},
})

// Other SQL readers use these spellings in their own comparisons.
const (
	// JSSQLQuery names a query method, also used in dotted suffixes.
	JSSQLQuery = "query"
	// JSSQLRun names a method that runs a statement.
	JSSQLRun = "run"
	// JSSQLExec names an SQL client method for executing statements.
	JSSQLExec = "exec"
)

// JSSQLMethod marks a final member name in the statement reader.
type JSSQLMethod struct{}

// JSSQLMethods lists the seven names considered by the statement reader.
// A name alone does not identify a database client.
var JSSQLMethods = declare(lang.JavaScript, tagSQL, map[string]JSSQLMethod{
	JSSQLQuery: {},
	JSSQLRun:   {},
	"all":      {},
	"get":      {},
	JSSQLExec:  {},
	"execute":  {},
	"raw":      {},
})

// NodeProcess is the identifier of the Node global. The reader checks local bindings.
const NodeProcess = "process"

// NodeProcessExit is a method that ends a path on the Node global.
type NodeProcessExit struct{}

// NodeProcessExits uses the property name after the reader checks the receiver text.
var NodeProcessExits = declare(lang.JavaScript, tagControlFlow, map[string]NodeProcessExit{
	"exit": {},
})

// NextNavigation is the module from which the reader resolves navigation imports.
const NextNavigation = "next/navigation"

const (
	nextRedirect          = "redirect"
	nextPermanentRedirect = "permanentRedirect"
)

// JSNextNavigationExit marks a named import the reader treats as ending a path.
type JSNextNavigationExit struct{}

// JSNextNavigationExits uses the original export name even when the import has an alias.
var JSNextNavigationExits = declare(lang.JavaScript, tagControlFlow, map[string]JSNextNavigationExit{
	nextRedirect:          {},
	nextPermanentRedirect: {},
	"notFound":            {},
	"forbidden":           {},
	"unauthorized":        {},
})

// JSNextNavigationRedirect marks an export that accepts a redirect destination.
type JSNextNavigationRedirect struct{}

// JSNextNavigationRedirects answers a narrower question than the exit check.
var JSNextNavigationRedirects = declare(lang.JavaScript, tagRedirect, map[string]JSNextNavigationRedirect{
	nextRedirect:          {},
	nextPermanentRedirect: {},
})

// These methods appear in other decisions with narrower requirements.
// JSFind above is also a receiver read.
const (
	// JSConcat links receiver reads to the way the reader combines route lists.
	JSConcat = "concat"
	// JSEvery also tells the reader to look for a callback that tests every element.
	JSEvery = "every"
	// JSFilter also tells the React reader to keep the receiver as the source of selected elements.
	JSFilter = "filter"
	// JSFlatMap also tells the React reader to follow the callback result.
	JSFlatMap = "flatMap"
	// JSForEach also marks a loop that can register routes from a list.
	JSForEach = "forEach"
	// JSIncludes also identifies the Boolean membership test in a condition.
	JSIncludes = "includes"
	// JSIndexOf also identifies a membership test that returns a position.
	JSIndexOf = "indexOf"
	// JSJoin also tells the text reader to combine the pieces of a list.
	JSJoin = "join"
	// JSMap also tells the React reader to use the callback result for the new collection.
	JSMap = "map"
	// JSReduce also marks a call whose callback takes an accumulator.
	JSReduce = "reduce"
	// JSSlice also identifies a call that selects part of a string.
	JSSlice = "slice"
	// JSSome also tells the reader to look for a callback that tests for a match.
	JSSome = "some"
)

const (
	// JSPush also identifies the arguments appended to a list.
	JSPush = "push"
	// JSPop also selects the last part of a list.
	JSPop = "pop"
	// JSShift also selects the first part of a list.
	JSShift = "shift"
)

// JSReceiverWrite names a method that changes a collection in the constant collection check.
type JSReceiverWrite struct{}

// JSReceiverWrites tests the property name after the reader matches the receiver.
// Assignments and Object.assign have separate syntax checks.
var JSReceiverWrites = declare(lang.JavaScript, tagReceiverWrite, map[string]JSReceiverWrite{
	JSPush: {}, "unshift": {}, "splice": {}, JSPop: {}, JSShift: {},
	"fill": {}, "copyWithin": {}, "add": {}, "set": {}, "delete": {}, "clear": {},
})

// JSReceiverRead is a method the route reader treats as leaving its receiver unchanged.
type JSReceiverRead struct{}

// JSReceiverReads uses the property name alone. The reader counts assignments
// separately, even when the same object also has a call on this list.
var JSReceiverReads = declare(lang.JavaScript, tagReceiverRead, map[string]JSReceiverRead{
	"at":       {},
	JSConcat:   {},
	"entries":  {},
	JSEvery:    {},
	JSFilter:   {},
	JSFind:     {},
	"flat":     {},
	JSFlatMap:  {},
	JSForEach:  {},
	JSIncludes: {},
	JSIndexOf:  {},
	JSJoin:     {},
	"keys":     {},
	JSMap:      {},
	JSReduce:   {},
	JSSlice:    {},
	JSSome:     {},
	"values":   {},
})

const (
	// JSPromise also identifies the global constructor in a forwarding wrapper.
	JSPromise = "Promise"
	// JSCatch also marks the error handler of a forwarded promise.
	JSCatch = "catch"
	// JSFinally also tells the reader to follow a promise back to its receiver.
	JSFinally = "finally"
	// JSReplace also marks a single replacement in a known template.
	JSReplace = "replace"
	// JSReplaceAll also distinguishes a global replacement from a single literal change.
	JSReplaceAll = "replaceAll"
	// JSSetImmediate also selects the first argument of the corresponding Node timer.
	JSSetImmediate = "setImmediate"
	// JSSetInterval also marks a repeating timer in the browser reader.
	JSSetInterval = "setInterval"
	// JSSetTimeout also tells the reader to check a module for browser calls.
	JSSetTimeout = "setTimeout"
	// JSThen also identifies continuations that take their input in the first parameter.
	JSThen = "then"
)

// JSCallback marks names the reader treats as able to invoke a supplied function.
type JSCallback struct{}

// JSCallbacks lists candidates for the language callback check. The reader
// still resolves project bindings and counts receiver writes independently.
var JSCallbacks = declare(lang.JavaScript, tagCallback, map[string]JSCallback{
	JSPromise:        {},
	JSCatch:          {},
	JSEvery:          {},
	JSFilter:         {},
	JSFinally:        {},
	JSFind:           {},
	"findIndex":      {},
	"findLast":       {},
	"findLastIndex":  {},
	JSFlatMap:        {},
	JSForEach:        {},
	"from":           {},
	JSMap:            {},
	"nextTick":       {},
	"queueMicrotask": {},
	JSReduce:         {},
	"reduceRight":    {},
	JSReplace:        {},
	JSReplaceAll:     {},
	JSSetImmediate:   {},
	JSSetInterval:    {},
	JSSetTimeout:     {},
	JSSome:           {},
	"sort":           {},
	JSThen:           {},
	"toSorted":       {},
})

// These six methods also occur in the narrower middleware name check.
const (
	JSLogDebug   = "debug"
	JSLogError   = "error"
	JSLogInfo    = "info"
	JSLogSilly   = "silly"
	JSLogVerbose = "verbose"
	JSLogWarn    = "warn"
)

// JSLogMethod identifies which logger bindings to check for a method.
type JSLogMethod struct {
	Console bool
	Winston bool
	Pino    bool
}

// JSLogMethods keeps overlapping memberships independent. The reader
// checks the receiver and keeps the evidence for the selected binding.
var JSLogMethods = declare(lang.JavaScript, tagLogging, map[string]JSLogMethod{
	JSLogDebug:   {Console: true, Winston: true, Pino: true},
	JSLogError:   {Console: true, Winston: true, Pino: true},
	"fatal":      {Pino: true},
	"http":       {Winston: true},
	JSLogInfo:    {Console: true, Winston: true, Pino: true},
	"log":        {Console: true, Winston: true},
	JSLogSilly:   {Winston: true},
	"trace":      {Console: true, Pino: true},
	JSLogVerbose: {Winston: true},
	JSLogWarn:    {Console: true, Winston: true, Pino: true},
})

// JSExpressUse is the Express registration that can omit the path.
const JSExpressUse = "use"

// JSExpressVerb gives the method reported for an exact registration name.
type JSExpressVerb struct {
	Method string
}

// JSExpressVerbs maps member names and raw computed keys to method labels.
// The reader checks the receiver and interprets other computed keys.
var JSExpressVerbs = declare(lang.JavaScript, tagEntry, map[string]JSExpressVerb{
	"get":        {Method: "GET"},
	"post":       {Method: "POST"},
	"put":        {Method: "PUT"},
	"patch":      {Method: "PATCH"},
	"delete":     {Method: "DELETE"},
	"del":        {Method: "DELETE"},
	"head":       {Method: "HEAD"},
	"options":    {Method: "OPTIONS"},
	"all":        {Method: "ALL"},
	JSExpressUse: {Method: "USE"},
})

// JSNextMethod is the zero-based position of a named App Router method.
type JSNextMethod uint8

// JSNextMethods gives analysis order for exact Next.js method exports.
// The route inventory uses the same names in source order.
var JSNextMethods = declare(lang.JavaScript, tagEntry, map[string]JSNextMethod{
	"GET":     0,
	"HEAD":    1,
	"POST":    2,
	"PUT":     3,
	"PATCH":   4,
	"DELETE":  5,
	"OPTIONS": 6,
})

// JSLogOption names a logger option whose value the reader skips in a log line.
type JSLogOption struct{}

// JSLogTransport is also a Pino member name. The reader checks the import separately.
const JSLogTransport = "transport"

// JSLogOptions lists the exact object keys skipped for Pino and Winston.
var JSLogOptions = declare(lang.JavaScript, tagLogging, map[string]JSLogOption{
	"enabled":           {},
	"exceptionHandlers": {},
	"exitOnError":       {},
	"format":            {},
	"level":             {},
	"levels":            {},
	"rejectionHandlers": {},
	"silent":            {},
	"timestamp":         {},
	JSLogTransport:      {},
	"transports":        {},
})

// JSMorganFormat names a predefined request log format that includes the URL.
type JSMorganFormat struct{}

// JSMorganFormats lists the exact names checked before custom format text.
var JSMorganFormats = declare(lang.JavaScript, tagLogging, map[string]JSMorganFormat{
	"combined": {},
	"common":   {},
	"dev":      {},
	"short":    {},
	"tiny":     {},
})

// JSWebCollectionMethod names a method on a request collection.
type JSWebCollectionMethod struct{}

const (
	// JSWebGet reads one value for a key.
	JSWebGet = "get"
	// JSWebGetAll selects a list while preserving the element kind.
	JSWebGetAll = "getAll"
	// JSWebHas checks membership without creating an input source.
	JSWebHas = "has"
	// JSWebKeys iterates the collection keys.
	JSWebKeys = "keys"
	// JSWebValues iterates the collection values.
	JSWebValues = "values"
	// JSWebEntries iterates the key and value pairs.
	JSWebEntries = "entries"
	// JSWebToString reads the whole collection as an iterable.
	JSWebToString = "toString"
	// JSWebGetSetCookie reads the collection without projecting a field.
	JSWebGetSetCookie = "getSetCookie"
)

// The reader shares these keys with its switch after checking the receiver.
var jsWebCollectionMethods = declare(lang.JavaScript, tagInput, map[string]JSWebCollectionMethod{
	JSWebGet:          {},
	JSWebGetAll:       {},
	JSWebHas:          {},
	JSWebKeys:         {},
	JSWebValues:       {},
	JSWebEntries:      {},
	JSWebToString:     {},
	JSForEach:         {},
	JSWebGetSetCookie: {},
})

// JSWebAwaitable marks a request or form entry method recognized by the
// reader's final check for an awaited call.
type JSWebAwaitable struct{}

const (
	// JSWebAwaitRequestJSON matches a request body read as JSON.
	JSWebAwaitRequestJSON = "request.json"
	// JSWebAwaitRequestText matches a request body read as text.
	JSWebAwaitRequestText = "request.text"
	// JSWebAwaitRequestArrayBuffer matches the array buffer reader on a request.
	JSWebAwaitRequestArrayBuffer = "request.arrayBuffer"
	// JSWebAwaitRequestBlob matches the blob reader on a request.
	JSWebAwaitRequestBlob = "request.blob"
	// JSWebAwaitRequestBytes matches the byte reader on a request.
	JSWebAwaitRequestBytes = "request.bytes"
	// JSWebAwaitRequestFormData retains the fallback after the earlier form promise check.
	JSWebAwaitRequestFormData = "request.formData"
	// JSWebAwaitFormEntryArrayBuffer matches the array buffer reader on a form entry.
	JSWebAwaitFormEntryArrayBuffer = "formEntry.arrayBuffer"
	// JSWebAwaitFormEntryText matches a text read on a form entry.
	JSWebAwaitFormEntryText = "formEntry.text"
	// JSWebAwaitFormEntryBytes matches a byte read on a form entry.
	JSWebAwaitFormEntryBytes = "formEntry.bytes"
)

// The reader shares these spellings with its compiled switch.
var jsWebAwaitables = declare(lang.JavaScript, tagInput, map[string]JSWebAwaitable{
	JSWebAwaitRequestJSON:          {},
	JSWebAwaitRequestText:          {},
	JSWebAwaitRequestArrayBuffer:   {},
	JSWebAwaitRequestBlob:          {},
	JSWebAwaitRequestBytes:         {},
	JSWebAwaitRequestFormData:      {},
	JSWebAwaitFormEntryArrayBuffer: {},
	JSWebAwaitFormEntryText:        {},
	JSWebAwaitFormEntryBytes:       {},
})

// JSUploadClientField marks a file property supplied by the client to a Multer callback.
type JSUploadClientField struct{}

const (
	// JSUploadOriginalName is the filename property used by callbacks and request projections.
	JSUploadOriginalName = "originalname"
	// JSUploadMIMEType is the file's declared media type property.
	JSUploadMIMEType = "mimetype"
)

// The callback walks and the individual property comparisons share these spellings.
var jsUploadClientFields = declare(lang.JavaScript, tagInput, map[string]JSUploadClientField{
	JSUploadOriginalName: {},
	JSUploadMIMEType:     {},
})
