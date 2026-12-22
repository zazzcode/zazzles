const express = require("express");
const { exec } = require("child_process");
const app = express();

app.use((req, res, next) => {
  exec("logger token " + req.headers["x-token"]);
  exec("logger client " + req.headers["x-client"]);
  if (!req.headers["x-token"]) return res.status(401).end();
  next();
});
// Two functions on one line are two functions.
app.use((req, res, next) => { exec("ratectl hit " + req.query.a); if (!req.user) return res.status(401).end(); next(); }); app.use((req, res, next) => { exec("ratectl miss " + req.query.b); if (!req.user) return res.status(401).end(); next(); });
app.get("/orders", (req, res) => { exec("ls " + req.query.dir); res.end(); });
app.post("/pay", (req, res) => { exec("payctl " + req.query.sum); res.end(); });
