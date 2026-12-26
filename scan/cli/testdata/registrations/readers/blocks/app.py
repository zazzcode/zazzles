import subprocess

from quillwire import Pipeline

from guard import Guard, audit, limiter
from store import archive

bus = Pipeline()


def orders(req):
    return archive(req.query["rows"], req.query["name"])


def pay(req):
    return archive(["pay"], req.form["name"])


def export(req):
    return getattr(Guard, "export")(req.query["name"])


def ping(req):
    return "pong"


bus.route("/orders", orders, before=[audit, limiter("orders")])
bus.route("/pay", pay, before=[audit, limiter("pay")])
# The class is handed over for two routes and one of its methods for three others.
bus.route("/a", export, before=[Guard])
bus.route("/b", ping, before=[Guard])
bus.route("/c", ping, before=[Guard.check])
bus.route("/d", ping, before=[Guard.check])
bus.route("/e", ping, before=[Guard.check])
