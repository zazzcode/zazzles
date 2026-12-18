import subprocess


def purge(name):
    subprocess.run('rm -rf ' + name, shell=True)
