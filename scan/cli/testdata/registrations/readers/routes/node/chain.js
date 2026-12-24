const express = require('express');
const { exec } = require('child_process');
const app = express();
function trace(req, res, next) { res.on('finish', () => { exec('logger ' + req.query.id); }); next(); }
function load(req, res, next) { exec('load ' + req.query.a); next(); }
function list(req, res) { exec('list ' + req.query.c); res.send('l'); }
app.use(trace);
app.route('/k').get(load).get(trace, list);
app.route('/l').get(load).get(trace, list);
app.route('/m').get(load).get(trace, list);
app.route('/n').get(load).get(trace, list);
app.listen(3001);
