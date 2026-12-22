import subprocess


def warm_cache():
    subprocess.run(["cachectl", "warm"])


def notify_ops(event):
    subprocess.run("notify-ops " + event.text, shell=True)
