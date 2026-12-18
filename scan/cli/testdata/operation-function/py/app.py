import subprocess

from flask import Flask, render_template, request

from tools import purge as tools_purge, Vault
from other import purge as other_purge

app = Flask(__name__)
vault = Vault()


@app.get('/tools')
def tools_route():
    tools_purge(request.args.get('name'))
    return 'ok'


@app.get('/other')
def other_route():
    other_purge(request.args.get('name'))
    return 'ok'


@app.get('/vault')
def vault_route():
    vault.store(request.args.get('name'))
    return 'ok'


@app.get('/nested')
def nested_route():
    def run(value):
        subprocess.run('echo ' + value, shell=True)
    run(request.args.get('name'))
    return 'ok'


@app.get('/mapped')
def mapped_route():
    names = request.args.getlist('name')
    list(map(lambda n: subprocess.run('touch ' + n, shell=True), names))
    return 'ok'


@app.get('/panel')
def panel_route():
    return render_template('panel.html')
