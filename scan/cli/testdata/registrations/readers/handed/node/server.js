const express = require("express");
const { exec } = require("child_process");
const { check } = require("guardkit");
const app = express();

// The line hands over the result: only /admin/limits brings a value to this command.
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
