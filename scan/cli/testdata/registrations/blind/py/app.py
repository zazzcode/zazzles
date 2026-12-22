import subprocess

from quillwire import Pipeline, Feed

from auth import check_token, check_limit, log_sent
from handlers import list_orders, pay, ReportsHandler
from ops import warm_cache, notify_ops
from wiring import install

bus = Pipeline()
events = Feed()

bus.before(check_token)
bus.after("auth.audit_request")
bus.on_start(warm_cache)
events.subscribe(notify_ops)

bus.route("/orders", list_orders)
bus.route("/pay", pay, before=[check_limit])
bus.mount("/reports", ReportsHandler)
bus.route("/echo", lambda req: req.reply(subprocess.getoutput("echo " + req.query["msg"]), then=log_sent))

install(bus)
