import subprocess


def purge(name):
    subprocess.run('rm -f ' + name, shell=True)


class Vault:
    def store(self, name):
        subprocess.run('cp ' + name + ' /vault', shell=True)
