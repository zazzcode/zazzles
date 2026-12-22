import subprocess

from quillwire import guarded

from auth import AdminGuard


def list_orders(req):
    return subprocess.getoutput("grep " + req.query["q"] + " orders.csv")


def pay(req):
    return subprocess.getoutput("payctl charge " + req.form["amount"])


@guarded(AdminGuard)
class ReportsHandler:
    def get(self, req):
        return subprocess.getoutput("cat reports/" + req.query["name"])
