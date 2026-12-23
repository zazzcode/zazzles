import subprocess
from functools import wraps


def audited(view):
    subprocess.run("logger audited " + str(view), shell=True)
    return view


def clean(view):
    subprocess.run("logger clean " + str(view), shell=True)

    @wraps(view)
    def inner(req):
        subprocess.run("logger enter " + req.headers["x-user"], shell=True)
        return view(req)

    return inner


def deferred(view):
    subprocess.run("logger deferred " + str(view), shell=True)

    def enter(req):
        subprocess.run("logger start " + req.headers["x-user"], shell=True)

        return lambda: view(req, subprocess.run("logger later " + req.headers["x-user"], shell=True))

    return enter


def limited(name):
    subprocess.run("limitctl create " + name, shell=True)

    def mark(view):
        subprocess.run("limitctl mark " + str(view), shell=True)
        return lambda req: view(req, subprocess.run("limitctl hit " + req.headers["x-user"], shell=True))

    return mark


def blind(view):
    subprocess.run("logger blind " + str(view), shell=True)

    def closed(req):
        subprocess.run("logger closed " + req.headers["x-user"], shell=True)
        return "no"

    return closed


def stamped(view):
    subprocess.run("logger stamped " + str(view), shell=True)

    def stamp(req):
        subprocess.run("logger stamp " + req.headers["x-user"], shell=True)
        return view(req)

    return stamp


def opened(view):
    subprocess.run("logger opened " + str(view), shell=True)

    def open_it(req):
        subprocess.run("logger open " + req.headers["x-user"], shell=True)

        def later():
            subprocess.run("logger latest " + req.headers["x-user"], shell=True)

        return later

    return open_it


def swapped(view):
    subprocess.run("logger swapped " + str(view), shell=True)

    def swap(req):
        subprocess.run("logger swap " + req.headers["x-user"], shell=True)
        return view(req)

    return wraps(view)(swap)
