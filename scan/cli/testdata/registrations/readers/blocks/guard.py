import signal
import subprocess


# One function with a problem of its own and one inside a lambda.
def audit(req):
    subprocess.run("logger user " + req.headers["x-user"], shell=True)
    return list(map(lambda row: subprocess.run("logger row " + req.headers["x-row"], shell=True), req.rows))


# The returned function has a name. It is returned, on_stop is not.
def limiter(name):
    def hit(req):
        subprocess.run("ratectl hit " + req.headers["x-client"], shell=True)
        return [subprocess.run("ratectl log " + c, shell=True) for c in req.clients]

    def on_stop(sig, reason):
        subprocess.run("ratectl stop " + reason, shell=True)

    signal.signal(15, on_stop)
    return hit


class Guard:
    def check(req):
        subprocess.run("logger check " + req.headers["x-token"], shell=True)

    # No line hands this method over: the one that hands the class over does not say that it runs.
    @staticmethod
    def export(name):
        return subprocess.getoutput("cat " + name)
