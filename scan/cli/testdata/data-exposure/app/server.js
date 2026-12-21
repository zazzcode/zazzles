const express = require('express');
const mysql = require('mysql2');
const { trace } = require('./trace');
const worker = require('./worker');
const app = express();
const db = mysql.createConnection({});

app.get('/one', (req, res) => { trace(req); res.end(); });
app.get('/two', (req, res) => { trace(req); res.end(); });
app.get('/present', (req, res) => { console.log('signed in', Boolean(req.headers.authorization)); res.end(); });
app.post('/body', (req, res) => { console.log(req.body); res.end(); });
app.get('/state', (req, res) => { res.json(process.memoryUsage()); });
app.get('/find', (req, res) => { db.query("SELECT name FROM item WHERE id = " + req.query.id); res.end(); });
app.listen(8080, worker.ready);
