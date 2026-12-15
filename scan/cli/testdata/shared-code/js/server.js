const express = require('express');
const { findByName, themeName } = require('./lib/store');
const app = express();

app.get('/one', (req, res) => {
  findByName(req.query.name);
  res.send('<p>' + themeName(req) + '</p>');
});

app.get('/two', (req, res) => {
  findByName(req.query.title);
  res.send('<div>' + themeName(req) + '</div>');
});

app.get('/three', (req, res) => {
  findByName(Number(req.query.shelf));
  res.end();
});

app.listen(3000);
