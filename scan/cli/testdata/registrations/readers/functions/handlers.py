from store import archive, lookup


def list_orders(req):
    return lookup(req.query["table"], "orders")


def pay(req):
    return lookup("payments", req.form["name"])


def refund(req):
    return "refunded"


def export(req):
    return archive(req.query["name"])
