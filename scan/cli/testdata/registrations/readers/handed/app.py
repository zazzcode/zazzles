import subprocess

from quillwire import Pipeline

from rules import (Base, audited, choose, collect, fence, guarded, limited, make, once, probe, quota, screen, seal,
                   session, tagged, trail)

bus = Pipeline()


def ping(req):
    return "pong"


# The callback goes to an object with routes, so it is a function of its own.
def note(req):
    subprocess.run("logger user " + req.headers["x-user"], shell=True)
    bus.after_response(lambda res: subprocess.run("logger row " + req.headers["x-row"], shell=True))


bus.route("/a", ping, before=[session, quota("a"), choose(True), note, trail, limited("a"), fence("a"),
                               make, collect, once(screen), seal])
bus.route("/b", ping, before=[session, quota("b"), choose(False), note, trail, limited("b"), fence("b"),
                               make, collect, once(screen), seal])


@bus.get("/c")
@audited
@tagged(probe)
@guarded
@limited("c")
def cart(req):
    return "c"


@bus.get("/d")
@audited
@tagged(probe)
@guarded
@limited("d")
def desk(req):
    return "d"


def relabel(req):
    audited(req.query["view"])
    return guarded(req.query["view"])


bus.route("/admin/marks", relabel)


class Reports(Base):
    def get(self, req):
        return "reports"


class Orders(Base):
    def get(self, req):
        return "orders"


bus.mount("/reports", Reports)
bus.mount("/orders", Orders)
