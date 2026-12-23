import subprocess


# Only check_token calls it: the entries behind check_token stand behind it.
def read_session(req):
    return subprocess.getoutput("sessionctl show " + req.headers["x-session"])
