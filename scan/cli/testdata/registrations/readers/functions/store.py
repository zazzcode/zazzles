import subprocess


# Two problems, each reached by another route.
def lookup(table, name):
    rows = subprocess.getoutput("grep id " + table)
    return rows + subprocess.getoutput("cat rows/" + name)


# One route reaches it.
def archive(name):
    subprocess.run("tar czf out.tgz " + name, shell=True)
    return subprocess.getoutput("ls -l " + name)
