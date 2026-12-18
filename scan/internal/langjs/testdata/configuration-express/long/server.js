const express = require('express')
const session = require('express-session')

const app = express()
app.use('/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', session({ secret: 's', cookie: { httpOnly: false } }))
app.get('/health', (req, res) => { res.send('ok') })
