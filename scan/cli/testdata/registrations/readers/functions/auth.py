import subprocess

from session import read_session


# Registered for three routes, with two problems of its own and a helper it calls.
def check_token(req):
    subprocess.run("logger token " + req.headers["x-token"], shell=True)
    subprocess.run("logger client " + req.headers["x-client"], shell=True)
    return read_session(req)


# A method is a function of its own.
class SessionGuard:
    def open(req):
        subprocess.run("sessionctl touch " + req.headers["x-session"], shell=True)


# The returned function has no name of its own.
def limiter(name):
    return lambda req: subprocess.run("ratectl hit " + req.headers["x-client"], shell=True)
