# A framework that the scanner does not know: the route is found by its form.
import os

from acme.web import Kernel, request

web = Kernel()


@web.get("/files")
def files():
    return os.popen("ls " + request.args["dir"]).read()


@web.get("/go")
def go():
    return web.redirect(request.args["next"])
