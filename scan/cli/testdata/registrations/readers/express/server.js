const express = require('express');
const { exec } = require('child_process');
const { requireLogin, audit, adminOnly, rateLimit } = require('./auth');
const app = express();
const admin = express.Router();

app.get('/early', (req, res) => { exec(req.query.c); res.send('e'); });
app.use(audit);
app.use(requireLogin);
admin.use(adminOnly);
admin.get('/stats', (req, res) => { exec(req.query.c); res.send('s'); });
app.use('/admin', admin);
app.get('/orders', rateLimit, (req, res) => { exec(req.query.c); res.send('o'); });
app.listen(3000);
