"""HTTPS fixture bound to in-container loopback, serving only enumerated responses."""

import hashlib
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
from pathlib import Path
import ssl
import sys


def serve(root, tls):
    entries = json.loads((root / "corpus.json").read_bytes())
    artifacts = {}
    for name, expected in entries.items():
        data = (root / name).read_bytes()
        if hashlib.sha256(data).hexdigest() != expected:
            raise ValueError("fixture digest mismatch")
        artifacts[name] = data

    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            parts = self.path.split("/")
            data = artifacts.get(f"feed/{parts[2]}-{parts[3]}.json") if (
                len(parts) == 5 and parts[1] == "pypi" and parts[-1] == "json"
            ) else None
            self.send_response(200 if data is not None else 404)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            if data is not None:
                self.wfile.write(data)
                sys.stdout.write(json.dumps({
                    "request_sha256": hashlib.sha256(self.path.encode()).hexdigest(),
                    "response_sha256": hashlib.sha256(data).hexdigest(),
                }) + "\n")
                sys.stdout.flush()

    server = HTTPServer(("127.0.0.1", 443), Handler)
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.load_cert_chain(tls / "cert.pem", tls / "key.pem")
    server.socket = context.wrap_socket(server.socket, server_side=True)
    server.serve_forever()


if __name__ == "__main__":
    serve(Path(sys.argv[1]), Path(sys.argv[2]))
