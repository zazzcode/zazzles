import subprocess


def check_token(req):
    return req.headers.get("x-token") == "s3cret"


def check_limit(req):
    return int(req.form["amount"]) < 1000


def audit_request(req):
    subprocess.run("logger visited " + req.path, shell=True)


def rate_limit(req):
    subprocess.run("ratectl hit " + req.headers["x-client"], shell=True)


def log_sent(resp):
    print("sent", resp.status)


class AdminGuard:
    def check(self, req):
        return req.user.role == "admin"
