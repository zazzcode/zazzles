import subprocess


# Handed over itself, without a problem of its own: its helper has the two routes.
def session(req):
    touch(req.headers["x-session"])


def touch(value):
    subprocess.run("sessionctl touch " + value, shell=True)


# Its result is handed over: its own code runs once, before any request. Neither this
# code nor the helper that only it calls has the routes. The function that it returns has them,
# and so has the helper of that one.
def quota(name):
    subprocess.run("ratectl create " + name, shell=True)
    make_folder(name)

    def enter(req):
        count(req.headers["x-client"])

    return enter


def make_folder(name):
    subprocess.run("mkdir -p quota/" + name, shell=True)


def count(client):
    subprocess.run("ratectl hit " + client, shell=True)


# LIMIT: a mark hands over the function itself, so its setup code has the routes too.
def guarded(view):
    subprocess.run("logger mark " + str(view), shell=True)

    def inner(req):
        subprocess.run("logger enter " + req.headers["x-user"], shell=True)
        return view(req)

    return inner


# A mark that is called: what its result returns runs on a request, one step further.
def limited(name):
    subprocess.run("limitctl create " + name, shell=True)

    def mark(view):
        def inner(req):
            subprocess.run("limitctl hit " + req.headers["x-client"], shell=True)
            return view(req)

        return inner

    return mark


# LIMIT: one of the two is returned, which one the code does not say. Both have the routes.
def choose(strict):
    return (lambda req: subprocess.run("logger strict " + req.headers["x-user"], shell=True)) if strict else (
        lambda req: subprocess.run("logger plain " + req.headers["x-user"], shell=True))


# A base class: the classes that extend it hold the handlers of two routes.
class Base:
    def record(self, req):
        subprocess.run("logger base " + req.headers["x-user"], shell=True)
