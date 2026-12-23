import subprocess

from quillwire import Pipeline, policy

from marks import audited, blind, clean, deferred, limited, opened, stamped, swapped
from plain import adapted, aliased, listed, picked, relayed

bus = Pipeline()


# The mark on top returns the function that it gets, so its setup code runs for no request;
# the function that clean returns runs for both.
@bus.get("/a")
@audited
@clean
def cart(req):
    return "a"


@bus.get("/b")
@audited
@clean
def desk(req):
    return "b"


# What deferred returns takes the place of the handler, also when it returns a function too. Only
# that further function calls what stands below, and nothing proves that it runs.
@bus.get("/c")
@deferred
@limited("c")
def shelf(req):
    return "c"


@bus.get("/d")
@deferred
@limited("d")
def lamp(req):
    return "d"


# blind never uses the function below it: what stamped returns runs for no request.
@bus.get("/e")
@blind
@stamped
def rug(req):
    return "e"


@bus.get("/f")
@blind
@stamped
def sofa(req):
    return "f"


# A mark that gives the result of a call, and a mark on a class: what runs is not proved.
@bus.get("/g")
@swapped
def door(req):
    return "g"


@bus.get("/h")
@swapped
def gate(req):
    return "h"


# A value in the arguments of a mark is handed over as by a plain line.
@bus.get("/i")
@policy.use(stamped)
@policy.use(relayed)
def roof(req):
    return "i"


@bus.get("/j")
@policy.use(stamped)
@policy.use(relayed)
def wall(req):
    return "j"


@bus.get("/q")
@opened
def hall(req):
    return "q"


@bus.get("/r")
@opened
def yard(req):
    return "r"


def ping(req):
    return "pong"


bus.route("/k", ping, before=[adapted, aliased, listed, picked("k"), relayed])
bus.route("/l", ping, before=[adapted, aliased, listed, picked("l"), relayed])


@clean
class Reports:
    def get(self, req):
        return "reports"


@clean
class Orders:
    def get(self, req):
        return "orders"


bus.mount("/reports", Reports)
bus.mount("/orders", Orders)


def relabel(req):
    audited(req.query["view"])
    clean(req.query["view"])
    deferred(req.query["view"])
    blind(req.query["view"])
    stamped(req.query["view"])
    swapped(req.query["view"])
    opened(req.query["view"])
    limited(req.query["view"])


bus.route("/admin/marks", relabel)
