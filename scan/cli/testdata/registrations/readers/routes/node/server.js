const express = require('express');
const { exec } = require('child_process');
const app = express();
function audit(req, res, next) { exec('logger ' + req.query.id); next(); }
function tenant(req, res, next) { if (!req.query.t) return res.status(400).end(); next(); }
function show(req, res) { exec('show ' + req.query.c); res.send('s'); }
app.use(audit);
app.get(['/a/:id?', '/b/:id?'], tenant, show);
app.get('/e/:x?', show); app.get('/f/:x?', show);
app.get('/plain', tenant, show);
app.get('/plain', tenant, show);
app.get('/two', (req, res, next) => { exec('first ' + req.query.a); next(); }, tenant, show);
const bus = new (require('events'))();
function follow(req) {
  bus.on('paid', (m) => { exec('paid ' + req.query.user); });
  bus.on('late', (m) => { exec('late ' + req.query.user); });
}
app.get('/follow', (req, res) => { follow(req); res.end(); });
app.get('/watch', (req, res) => { follow(req); res.end(); });
app.listen(3000);
