FROM python@sha256:228390eced221ad2986a3dd77e10b1accca6ba8ceb36f1572de1b346a337cc1a
COPY wheels/ /opt/wheels/
COPY tools.txt /opt/wheels/tools.txt
RUN python -m venv /opt/framework11 \
    && /opt/framework11/bin/python -m pip --isolated --disable-pip-version-check --no-cache-dir install --no-index --only-binary=:all: --find-links /opt/wheels --require-hashes -r /opt/wheels/tools.txt \
    && /opt/framework11/bin/python -m pip check
ENV PATH="/opt/framework11/bin:/usr/local/bin:/usr/bin:/bin"
COPY --chmod=755 audit-linux /opt/framework11/bin/audit
COPY fixture/ /opt/fixture/
COPY --chmod=644 tls/cert.pem tls/key.pem /opt/fixture/tls/
RUN chown -R 65534:65534 /opt/fixture/tls \
    && chmod 700 /opt/fixture/tls && chmod 600 /opt/fixture/tls/key.pem \
    && cp /opt/fixture/tls/cert.pem "$(python -c 'import certifi; print(certifi.where())')"
