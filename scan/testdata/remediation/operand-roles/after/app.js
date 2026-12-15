import express from 'express'
import { MongoClient, ObjectId } from 'mongodb'
import { exec } from 'child_process'

const db = new MongoClient('mongodb://localhost:27017').db('fixture')
const app = express()
app.use(express.json())

async function lookup(req, res) {
  const c = db.collection('items')
  res.json(await c.findOne({ k: { $eq: String(req.body.k) } }))
}

async function assign(req, res) {
  const c = db.collection('items')
  await c.updateOne({ done: false }, { $set: { k: req.body.k } })
  res.json({})
}

async function count(req, res) {
  const c = db.collection('items')
  res.json(await c.countDocuments({ j: req.body.j }))
}

async function pair(req, res) {
  const c = db.collection('items')
  const a = await c.countDocuments({ k: req.body.k })
  const b = await c.deleteOne({ j: req.body.j })
  res.json({ a, b })
}

async function rename(req, res) {
  const c = db.collection('items')
  const b = req.body
  await c.updateOne({ _id: b.id }, { $set: { name: String(b.name) } })
  res.json({})
}

async function carry(req, res) {
  const c = db.collection('items')
  const b = req.body
  const _id = new ObjectId(b.id)
  await c.updateOne({ _id }, { $set: { name: String(b.name) } })
  res.json({})
}

async function project(req, res) {
  const c = db.collection('items')
  const b = req.body
  const { id } = b
  await c.updateOne({ id }, { $set: { name: String(b.name) } })
  res.json({})
}

async function upsert(req, res) {
  const c = db.collection('items')
  const { email, name } = req.body
  await c.updateOne({ email }, { $set: { email: String(email), name } }, { upsert: true })
  res.json({})
}

function list(req, res) {
  exec('ls ' + req.query.dir)
  res.json({})
}

function greet(req, res) {
  res.send('<p>' + req.query.name + '</p>')
}

app.post('/lookup', lookup)
app.post('/assign', assign)
app.post('/count', count)
app.post('/pair', pair)
app.post('/rename', rename)
app.post('/carry', carry)
app.post('/project', project)
app.post('/upsert', upsert)
app.get('/list', list)
app.get('/greet', greet)
app.listen(3000)
