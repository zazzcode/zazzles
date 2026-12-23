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


# A mark: its own code runs once, when the module loads, and the function that it returns takes
# the place of the handler. The one function that it returns has the routes, its own code has
# none. The code of the mark proves it, so the saved row names inner.
def guarded(view):
    subprocess.run("logger mark " + str(view), shell=True)

    def inner(req):
        subprocess.run("logger enter " + req.headers["x-user"], shell=True)
        return view(req)

    return inner


# The same one step further in: @limited("c") runs inner on a request, so inner has /c and /d.
# limited("a") hands mark over, which returns a function too: neither has /a and /b.
def limited(name):
    subprocess.run("limitctl create " + name, shell=True)

    def mark(view):
        subprocess.run("limitctl mark " + str(view), shell=True)

        def inner(req):
            subprocess.run("limitctl hit " + req.headers["x-client"], shell=True)
            return view(req)

        return inner

    return mark


# One of the two is returned, which one the code does not say. Neither has the routes.
def choose(strict):
    return (lambda req: subprocess.run("logger strict " + req.headers["x-user"], shell=True)) if strict else (
        lambda req: subprocess.run("logger plain " + req.headers["x-user"], shell=True))


# A base class: the classes that extend it hold the handlers of two routes.
class Base:
    def record(self, req):
        subprocess.run("logger base " + req.headers["x-user"], shell=True)


# A middleware that returns a function of its own: the row names none, neither has the routes.
def trail(req):
    subprocess.run("logger trail " + req.headers["x-user"], shell=True)

    def later(res):
        subprocess.run("logger later " + req.headers["x-row"], shell=True)

    return later


# Its result is handed over, and the function that it returns has no finding and so no row in
# the report: the own code and its helper still have none of the two routes.
def fence(name):
    subprocess.run("fencectl create " + name, shell=True)
    mend(name)

    def enter(req):
        return None

    return enter


def mend(name):
    subprocess.run("fencectl mend " + name, shell=True)
