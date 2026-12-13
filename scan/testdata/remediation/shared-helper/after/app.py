from flask import Flask, request
import sqlite3

app = Flask(__name__)

def fetch(value):
    db = sqlite3.connect(":memory:")
    return db.execute("SELECT ?", (value,)).fetchall()

@app.get("/one")
def one():
    return str(fetch(request.args["id"]))

@app.get("/two")
def two():
    return str(fetch(request.args["id"]))
