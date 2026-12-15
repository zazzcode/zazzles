import sqlite3

from flask import request


def connection():
    return sqlite3.connect('items.db')


def find_by_name(name):
    return connection().execute('SELECT * FROM items WHERE name = ?', (name,))


def theme_name():
    theme = request.cookies.get('theme')
    return theme
