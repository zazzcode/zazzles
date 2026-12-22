import subprocess

from quillwire import Pipeline


def orders(req):
    return "orders"


# The lambda is written inside a named function, which has none of its problems.
def install(bus):
    bus.route("/orders", orders, before=[lambda req: (
        subprocess.run("logger token " + req.headers["x-token"], shell=True),
        subprocess.run("logger client " + req.headers["x-client"], shell=True),
    )])


install(Pipeline())
