package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/lang"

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
