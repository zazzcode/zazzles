const express = require("express");
const { exec } = require("child_process");
const { check } = require("guardkit");
const app = express();

// The line hands over the result: the own code runs once, only /admin/limits brings a value to it.
function limiter(name) {
  exec("ratectl create " + name);
  return (req, res, next) => { if (!req.query.k) return res.status(400).end(); exec("ratectl hit " + req.query.k); next(); };
}
app.get("/orders", limiter("orders"), (req, res) => { res.end("orders"); });
app.get("/pay", limiter("pay"), (req, res) => { res.end("pay"); });
app.get("/admin/limits", (req, res) => { limiter(req.query.name); res.end("created"); });

// The module's own check is returned, not the function expression with that name.
function watcher(bus) {
  bus.on("stop", function check(sig) { exec("ratectl stop " + sig); });
  return check;
}
app.get("/c", watcher(process), (req, res) => { res.end("c"); });
app.get("/d", watcher(process), (req, res) => { res.end("d"); });

// The returned function has no finding, so the report has no row for it.
function stamp(name) { exec("gatectl stamp " + name); }
function gate(name) {
  exec("gatectl create " + name);
  stamp(name);
  return (req, res, next) => { if (!req.headers.host) return res.status(400).end(); next(); };
}
app.get("/e", gate("e"), (req, res) => { res.end("e"); });
app.get("/f", gate("f"), (req, res) => { res.end("f"); });
app.get("/admin/gates", (req, res) => { gate(req.query.name); res.end("created"); });

// Handed over itself, and it returns a function that stands beside it.
function pass(req, res, next) { next(); }
function make(app) { exec("makectl make " + app.query.u); return pass; }
app.get("/g", make, (req, res) => { res.end("g"); });
app.get("/h", make, (req, res) => { res.end("h"); });
