import subprocess


# A shared helper with a problem of its own and one inside a lambda.
def archive(rows, name):
    subprocess.run("tar czf out.tgz " + name, shell=True)
    return list(map(lambda row: subprocess.getoutput("ls -l " + name), rows))


# Only its own lambda and itself reach the problem.
def rebuild(rows, command):
    return list(map(lambda row: subprocess.run("make " + command, shell=True), rows))
