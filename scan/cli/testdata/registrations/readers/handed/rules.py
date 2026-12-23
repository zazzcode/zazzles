import subprocess


# Handed over itself, without a problem of its own: the problem is in the helper that it calls.
def session(req):
    touch(req.headers["x-session"])


def touch(value):
    subprocess.run("sessionctl touch " + value, shell=True)


# Its result is handed over: its own code and one helper run once, before any request; the
# function that it returns and another helper run for a request.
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


# A mark: the function that it returns runs for a request, its own code runs once. A saved row
# does not say so: it is the row of a middleware too.
def guarded(view):
    subprocess.run("logger mark " + str(view), shell=True)

    def inner(req):
        subprocess.run("logger enter " + req.headers["x-user"], shell=True)
        return view(req)

    return inner


# One step further in: as a mark, @limited("c") runs inner for a request; handed over by a call,
# limited("a") runs mark.
def limited(name):
    subprocess.run("limitctl create " + name, shell=True)

    def mark(view):
        subprocess.run("limitctl mark " + str(view), shell=True)

        def inner(req):
            subprocess.run("limitctl hit " + req.headers["x-client"], shell=True)
            return view(req)

        return inner

    return mark


# One of the two is returned, and the code does not say which one.
def choose(strict):
    return (lambda req: subprocess.run("logger strict " + req.headers["x-user"], shell=True)) if strict else (
        lambda req: subprocess.run("logger plain " + req.headers["x-user"], shell=True))


# A base class: the classes that extend it hold the handlers of two routes.
class Base:
    def record(self, req):
        subprocess.run("logger base " + req.headers["x-user"], shell=True)


# A middleware that returns a function of its own, as guarded does.
def trail(req):
    subprocess.run("logger trail " + req.headers["x-user"], shell=True)

    def later(res):
        subprocess.run("logger later " + req.headers["x-row"], shell=True)

    return later


# Its result is handed over, and the function that it returns has no finding and so no row in
# the report.
def fence(name):
    subprocess.run("fencectl create " + name, shell=True)
    mend(name)

    def enter(req):
        return None

    return enter


def mend(name):
    subprocess.run("fencectl mend " + name, shell=True)


# Handed over itself, and it returns a function that stands beside it, or a list of functions.
def make(req):
    subprocess.run("makectl make " + req.headers["x-user"], shell=True)
    return session


def collect(req):
    subprocess.run("makectl collect " + req.headers["x-user"], shell=True)
    rules = []

    def rule(again):
        return None

    rules.append(rule)
    return rules


# It drops the function that it gets: screen, probe and seal run for no request.
def once(fn):
    def closed(req):
        return "closed"

    return closed


def tagged(fn):
    def keep(view):
        return view

    return keep


def screen(req):
    subprocess.run("screenctl screen " + req.headers["x-user"], shell=True)


def probe(req):
    subprocess.run("screenctl probe " + req.headers["x-user"], shell=True)


def seal(req):
    subprocess.run("screenctl seal " + req.headers["x-user"], shell=True)


seal = once(seal)


# A mark that returns the function that it marks: its code runs once, for no request.
def audited(view):
    subprocess.run("logger audited " + str(view), shell=True)
    return view
