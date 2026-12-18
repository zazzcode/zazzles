const express = require('express')
const session = require('express-session')

const app = express()
const prefix = process.env.MOUNT_PREFIX
app.use(prefix, session({ secret: 's', cookie: { httpOnly: false } }))
app.get('/health', (req, res) => { res.send('ok') })
