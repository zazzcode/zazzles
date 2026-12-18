const express = require('express')
const session = require('express-session')

const app = express()
const shared = express.Router()
shared.use(session({ secret: 's', cookie: { httpOnly: false } }))
shared.get('/items', (req, res) => { res.send('ok') })
app.use('/a', shared)
app.use('/b', shared)
