from flask import Flask, request

from store import find_by_name, theme_name

app = Flask(__name__)


@app.get('/one')
def one():
    find_by_name(request.args.get('name'))
    return '<p>' + theme_name() + '</p>'


@app.get('/two')
def two():
    find_by_name(request.args.get('title'))
    return '<div>' + theme_name() + '</div>'


@app.get('/three')
def three():
    find_by_name(int(request.args.get('shelf')))
    return 'ok'
