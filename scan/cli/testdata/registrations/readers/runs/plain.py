import subprocess
from functools import update_wrapper


# Each returns a function written in it, in another form: neither function has the routes.
def adapted(req):
    subprocess.run("logger adapted " + req.headers["x-user"], shell=True)

    def inner(res):
        subprocess.run("logger adapt " + res.headers["x-user"], shell=True)

    return update_wrapper(inner, adapted)


def aliased(req):
    subprocess.run("logger aliased " + req.headers["x-user"], shell=True)

    def inner(res):
        subprocess.run("logger alias " + res.headers["x-user"], shell=True)

    result = inner
    return result


def listed(req):
    subprocess.run("logger listed " + req.headers["x-user"], shell=True)
    return [lambda res: subprocess.run("logger list " + res.headers["x-user"], shell=True)]


# The call can give either: not proved, so neither.
def picked(name):
    def one(req):
        subprocess.run("logger one " + req.headers["x-user"], shell=True)

    if name == "k":
        return None
    return one


# What a call gives is not read, so the function handed over keeps the routes (a limit).
def relayed(req):
    subprocess.run("logger relayed " + req.headers["x-user"], shell=True)

    def helper(value):
        return value

    return helper(req)
