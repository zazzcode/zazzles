const express = require('express');
const { Archive, Mirror } = require('./lib/services');
const shelf = require('./lib/shelf');
const app = express();
const archive = new Archive();
const mirror = new Mirror();

app.get('/archive/open', (req, res) => {
  archive.open(req.query.name);
  res.end();
});

app.get('/archive/seal', (req, res) => {
  archive.seal(req.query.name);
  res.end();
});

app.get('/mirror/open', (req, res) => {
  mirror.open(req.query.name);
  res.end();
});

app.get('/shelf', shelf.index);

app.get('/status', (req, res) => {
  res.send('up');
});

app.listen(3000);
