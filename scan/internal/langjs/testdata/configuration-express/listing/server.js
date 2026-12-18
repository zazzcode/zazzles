const express = require('express')
const serveIndex = require('serve-index')

const app = express()
const files = express.Router()
files.use('/list', serveIndex('ftp'))
files.get('/readme', (req, res) => { res.send('ok') })
app.use('/a', files)
app.use('/b', files)
