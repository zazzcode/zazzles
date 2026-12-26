package langjs

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestRelevantSourceOfTheMount: the file that mounts the router of the entry runs a
// middleware first, and another router and a function of it stay out.
func TestRelevantSourceOfTheMount(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}"
	const server = "const express = require('express')\nconst items = require('./items')\nconst app = express()\n" + digits + "\nfunction unused() {\n  return 1\n}\n" +
		"app.use(digits)\napp.use('/items', items)\napp.get('/y', (req, res) => {\n  res.send('other route')\n})\n"
	const items = "const express = require('express')\nconst { createPool } = require('mysql')\nconst router = express.Router()\nconst db = createPool({ host: 'localhost' })\n" +
		"router.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})\nmodule.exports = router"
	relevantLanguages(t, func(t *testing.T, ext string) {
		_, shown := relevantRecord(t, map[string]string{"server." + ext: server, "items." + ext: items})
		checkShown(t, shown["server"], []string{digits, "app.use(digits)\napp.use('/items', items)"}, []string{"function unused", "other route"})
		checkNamed(t, shown["server"], "GET /y")
	})
}

// mountedItems is a router whose record the tests of the mount read.
const mountedItems = "const express = require('express')\nconst { createPool } = require('mysql')\nconst router = express.Router()\nconst db = createPool({ host: 'localhost' })\n" +
	"router.get('/x', (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n})\nmodule.exports = router"

// TestRelevantSourceOfAMountInAFunction: of a function that mounts the router, the request
// has the first lines, what runs before the mount with what that reads, and the mount. The
// rest is named, and so is the function.
func TestRelevantSourceOfAMountInAFunction(t *testing.T) {
	for _, tt := range []struct {
		name, server string
		want, named  []string
		not          []string
	}{
		// The form of server.js in vulnerable-node, shortened.
		{"a function that is declared", `const express = require("express");
const session = require("express-session");
const crypto = require("crypto");
const config = require("./config");

async function main() {
  const app = express();
  const unused = require("unused");
  // a note
  app.use((req, res, next) => {
    res.locals.logged = !!req.session;
    next();
  });
  app.use(
    session({
      secret: config.sessionSecret,
    })
  );
  app.use(require("./items"));
  app.use("/api/v1", require("./other"));

  app.use((req, res) => res.status(404).render("error", { message: "Not found" }));
  app.get("/health", (req, res) => res.end());
  app.listen(config.port, () =>
    console.log("running")
  );
}

main().catch((err) => {
  console.error(err);
});`,
			[]string{"async function main() {\n  const app = express();\n", "    res.locals.logged = !!req.session;\n    next();\n  });\n", "      secret: config.sessionSecret,\n    })\n  );\n  app.use(require(\"./items\"));\n",
				"const config = require", "const session = require", "main().catch((err) => {\n  console.error(err);\n});"},
			[]string{"main", "crypto", "unused", "app.use("}, []string{"./other", "Not found", "app.listen", "a note", "unused"}},
		{"a function that is a value", `const express = require('express')
const start = async () => {
  const app = express()
  const router = require('./items')
  const other = require('./other')
  function unused() {
    return 1
  }
  app.use(digits)
  app.use('/x', router)
  app.use('/y', other)
  function digits(req, res, next) {
    req.query.id = String(Number(req.query.id))
    next()
  }
  app.listen(1)
}
start()`,
			[]string{"const start = async () => {\n  const app = express()\n  const router = require('./items')\n", "  app.use(digits)\n  app.use('/x', router)\n", "    req.query.id = String(Number(req.query.id))\n", "start()"},
			[]string{"start", "other", "unused", "app.listen(1)"}, []string{"./other", "return 1", "app.use('/y'", "app.listen"}},
		{"a function that is called where it stands", `const express = require('express')
const { digits } = require('./digits');
(async function () {
  const app = express()
  app.use(digits)
  app.use('/x', require('./items'))
  app.listen(1)
})().catch((err) => {
  report(err)
})`,
			[]string{"(async function () {\n  const app = express()\n  app.use(digits)\n  app.use('/x', require('./items'))\n})().catch((err) => {\n  report(err)\n})", "const { digits }"},
			[]string{"app.listen(1)"}, []string{"app.listen"}},
		{"what follows sets a name that runs before", `const express = require('express')
let limit
function mount(app) {
  let depth = 1
  app.use((req, res, next) => { req.query.id = limit(req.query.id, depth); next() })
  app.use('/x', require('./items'))
  depth = 2
  limit = Number
  app.listen(1)
}
mount(express())`,
			[]string{"let limit\nfunction mount(app) {\n  let depth = 1\n", "  depth = 2\n  limit = Number\n"}, []string{"mount", "app.listen(1)"}, []string{"app.listen"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				_, shown := relevantRecord(t, map[string]string{"server." + ext: tt.server, "items." + ext: mountedItems})
				checkShown(t, shown["server"], tt.want, tt.not)
				for _, name := range tt.named {
					checkNamed(t, shown["server"], name)
				}
			})
		})
	}
}

// TestRelevantSourceOfANestedMount: a mount in a nested block or function leaves the
// statement whole, because what follows there can run first. So does another place of
// the record that is no mount. This pins a known limit: what follows is sent also when it
// cannot run first. Synthetic.
func TestRelevantSourceOfANestedMount(t *testing.T) {
	const items = "app.use('/x', require('./items'))"
	for name, body := range map[string]string{
		"a condition": "  if (process.env.ITEMS) {\n    " + items + "\n  }\n",
		"a try":       "  try {\n    " + items + "\n  } catch (err) {\n    throw err\n  }\n",
		"a loop":      "  for (const path of ['/x']) {\n    " + items + "\n  }\n",
		"a callback":  "  connect(() => {\n    " + items + "\n  })\n",
		"an operation": "  const db = createPool({ host: 'localhost' })\n  const router = express.Router()\n  router.get('/x', (req, res) => {\n    db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n    res.end()\n  })\n" +
			"  app.use(router)\n",
	} {
		t.Run(name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				main := "function main() {\n  const app = express()\n  const unused = 1\n" + body + "  app.use(late)\n  app.listen(1)\n}"
				files := map[string]string{"server." + ext: "const express = require('express')\nconst { createPool } = require('mysql')\nconst { connect, late } = require('./late')\n" + main + "\nmain()"}
				if name != "an operation" {
					files["items."+ext] = mountedItems
				}
				_, shown := relevantRecord(t, files)
				checkShown(t, shown["server"], []string{main}, nil)
			})
		})
	}
}

// registeredQuery is a handler in its own file, which the tests of the registration use.
const registeredQuery = "const { createPool } = require('mysql')\nconst db = createPool({ host: 'localhost' })\nexports.read = (req, res) => {\n  db.query('SELECT * FROM items WHERE id = ' + req.query.id)\n  res.end()\n}"

// TestRelevantSourceOfTheRegistration: the file that registers the route is sent when the
// handler is in another file, and a function around the registration is opened. A file
// that does not register the route is not sent. Synthetic.
func TestRelevantSourceOfTheRegistration(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n"
	const head = "const express = require('express')\nconst ctrl = require('./ctrl')\n"
	for _, tt := range []struct {
		name, routes string
		want, not    []string
	}{
		{"in a function", "const ctrl = require('./ctrl')\n" + digits + "module.exports = function (app) {\n  app.use(digits)\n  app.get('/x', ctrl.read)\n  app.use(late)\n}",
			[]string{digits[:len(digits)-1], "module.exports = function (app) {\n  app.use(digits)\n  app.get('/x', ctrl.read)\n", parse.SQLTextNotShown + "module.exports = function (app), app.use(late)]"}, []string{"app.use(late)"}},
		{"a parameter hook of the file", head + "const app = express()\n" + digits + "function unused() {\n  return 1\n}\napp.param('id', digits)\napp.get('/x/:id', ctrl.read)",
			[]string{digits[:len(digits)-1], "app.param('id', digits)\napp.get('/x/:id', ctrl.read)"}, []string{"return 1"}},
		{"a call that gets the application", head + "const chain = require('./chain')\nconst app = express()\nchain.install(app)\napp.route('/x').get(ctrl.read)",
			[]string{"const chain = require('./chain')", "chain.install(app)\napp.route('/x').get(ctrl.read)"}, nil},
		{"a registration that is not read", "const registry = require('registry')\nconst ctrl = require('./ctrl')\nregistry.before(check)\nregistry.add('/x', ctrl.read)",
			[]string{"registry.before(check)\nregistry.add('/x', ctrl.read)"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				_, shown := relevantRecord(t, map[string]string{"routes." + ext: tt.routes, "ctrl." + ext: registeredQuery,
					"other." + ext: head + "const app = express()\napp.use(digits)\napp.get('/y', ctrl.other)"})
				checkShown(t, shown["routes"], tt.want, tt.not)
				if shown["other"] != "" {
					t.Errorf("a file that does not register the route:\n%s", shown["other"])
				}
			})
		})
	}
}

// TestRelevantSourceOfAMountWithoutAPath pins a known limit: the file of a mount without
// a path in a function is not in the request at all, neither sent nor named. A path, a route
// in the function, or the same calls at file level bring it. Synthetic.
func TestRelevantSourceOfAMountWithoutAPath(t *testing.T) {
	const head = "const express = require('express')\nconst items = require('./items')\nconst { fix } = require('./fix')\n"
	for _, tt := range []struct {
		name, server string
		sent         bool
	}{
		{"the limit", head + "function start() {\n  const app = express()\n  app.use(fix)\n  app.use(items)\n  app.listen(1)\n}\nstart()", false},
		{"a path", head + "function start() {\n  const app = express()\n  app.use(fix)\n  app.use('/items', items)\n  app.listen(1)\n}\nstart()", true},
		{"a route in the function", head + "function start() {\n  const app = express()\n  app.use(fix)\n  app.use(items)\n  app.get('/y', fix)\n  app.listen(1)\n}\nstart()", true},
		{"at file level", head + "const app = express()\napp.use(fix)\napp.use(items)\napp.listen(1)", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			relevantLanguages(t, func(t *testing.T, ext string) {
				_, shown := relevantRecord(t, map[string]string{"server." + ext: tt.server, "items." + ext: mountedItems})
				if tt.sent {
					checkShown(t, shown["server"], []string{"app.use(fix)"}, nil)
				} else if shown["server"] != "" {
					t.Errorf("the known limit is gone; say so in the specification:\n%s", shown["server"])
				}
			})
		})
	}
}

// TestRelevantSourceOfRoutesInAFunction: another route in an opened function is another
// entry, as at file level. It is named, so a middleware behind many of them stays, and one
// that the request can reach is sent. Synthetic.
func TestRelevantSourceOfRoutesInAFunction(t *testing.T) {
	const digits = "function digits(req, res, next) {\n  req.query.id = String(Number(req.query.id))\n  next()\n}\n"
	routes := ""
	for i := range 20 {
		routes += fmt.Sprintf("  app.get('/v%d', (req, res) => {\n    res.send('%s')\n  })\n", i, strings.Repeat("x", 850))
	}
	const wide, own, late = "  app.get('*', (req, res, next) => {\n    next('wide')\n  })\n", "  app.use(digits)\n  app.get('/x', ctrl.read)\n", "  app.get('/:any', (req, res) => {\n    res.send('late')\n  })\n"
	relevantLanguages(t, func(t *testing.T, ext string) {
		u, shown := relevantRecord(t, map[string]string{"ctrl." + ext: registeredQuery,
			"routes." + ext: "const ctrl = require('./ctrl')\n" + digits + "module.exports = function (app) {\n" + routes + wide + own + late + "}"})
		checkShown(t, shown["routes"], []string{digits, wide, own}, []string{"xxx", "'late'"})
		for _, name := range []string{"GET /v0", "GET /v19", "GET /:any"} {
			checkNamed(t, shown["routes"], name)
		}
		if got := notWhole(u); len(got) > 0 {
			t.Errorf("cut for size: %v", got)
		}
	})
}
