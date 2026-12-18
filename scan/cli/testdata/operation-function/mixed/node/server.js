const express = require('express');
const { queueJob } = require('./lib/jobs');
const app = express();

app.post('/jobs', (req, res) => {
  queueJob(req.body.name);
  res.end();
});

app.listen(3000);
