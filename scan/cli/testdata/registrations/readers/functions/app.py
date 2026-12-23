from quillwire import Pipeline

from auth import check_token, SessionGuard, limiter
from handlers import list_orders, pay, refund, export

bus = Pipeline()

bus.route("/orders", list_orders, before=[check_token])
bus.route("/pay", pay, before=[check_token, SessionGuard.open, limiter("pay")])
bus.route("/refund", refund, before=[check_token, SessionGuard.open, limiter("refund")])
bus.route("/export", export)
