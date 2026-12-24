const express = require('express');
const { probe } = require('./probe');
const app = express();
app.get('/health', probe, (req, res) => { res.send('ok'); });
app.listen(3000);
