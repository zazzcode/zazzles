const express = require('express');
const app = express();

app.get('/who', (req, res) => { console.log('caller', req.headers.authorization); res.end(); });
app.listen(8080);
