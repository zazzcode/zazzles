const express = require("express");
const { exec } = require("child_process");
const { Pool } = require("pg");
const store = require("keystore-client");
const app = express();
const db = new Pool();

// One middleware with two problems, one of them inside a callback.
function audit(req, res, next) {
  if (!req.query.user) return res.status(400).end();
  db.query("SELECT id FROM users WHERE name = '" + req.query.user + "'").then((rows) => {
    exec("logger " + req.query.user);
    next();
  });
}
app.get("/orders", audit, (req, res) => { res.end("orders"); });
app.get("/pay", audit, (req, res) => { res.end("pay"); });

// The returned function is a function of its own, and its callback belongs to it.
function limiter(name) {
  return (req, res, next) => {
    if (!req.query.client) return res.status(400).end();
    exec("ratectl hit " + req.query.client);
    store.count(name).then((hits) => { exec("ratectl log " + req.query.client); next(); });
  };
}
app.get("/search", limiter("search"), (req, res) => { res.end("search"); });
app.get("/export", limiter("export"), (req, res) => { res.end("export"); });

// Two functions without a name in one setup function are two functions.
function setup() {
  app.use((req, res, next) => { if (!req.query.a) return res.status(400).end(); exec("logger a " + req.query.a); next(); });
  app.use((req, res, next) => { if (!req.query.b) return res.status(400).end(); exec("logger b " + req.query.b); next(); });
}
setup();

// No function is around this callback.
process.on("message", (message) => { exec("logger " + message.text); });

class Session {
  open(req, res, next) {
    if (!req.query.s) return res.status(400).end();
    exec("sessionctl open " + req.query.s);
    store.touch().then(() => { exec("sessionctl log " + req.query.s); next(); });
  }
}
const session = new Session();
app.get("/login", session.open, (req, res) => { res.end("login"); });
app.get("/logout", session.open, (req, res) => { res.end("logout"); });

// Two handlers of routes in one setup function are functions of their own, not callbacks of it.
function pages() {
  app.get("/help", (req, res) => { exec("logger h " + req.query.h); res.end("help"); });
  app.get("/about", (req, res) => { exec("logger i " + req.query.i); res.end("about"); });
}
pages();
