import subprocess

from flask import Flask, request

app = Flask(__name__)


def queue_job(name):
    subprocess.run('at now ' + name, shell=True)


@app.post('/jobs')
def jobs():
    queue_job(request.form.get('name'))
    return 'ok'
