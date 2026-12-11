FROM node@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f
COPY SHA256SUMS node-v24.21.0-linux-arm64.tar.gz npm-12.2.0.tgz pnpm-12.23.0.tgz pnpm-linux-arm64-12.23.0.tgz /opt/pins/
RUN cd /opt/pins && sha256sum -c SHA256SUMS \
    && mkdir -p /opt/framework11/bin /opt/framework11/npm /opt/framework11/pnpm \
    && tar xzf node-v24.21.0-linux-arm64.tar.gz --strip-components=2 -C /opt/framework11/bin node-v24.21.0-linux-arm64/bin/node \
    && tar xzf npm-12.2.0.tgz --strip-components=1 -C /opt/framework11/npm \
    && tar xzf pnpm-12.23.0.tgz --strip-components=1 -C /opt/framework11/pnpm \
    && ln -s ../npm/bin/npm-cli.js /opt/framework11/bin/npm \
    && tar xzf pnpm-linux-arm64-12.23.0.tgz --strip-components=1 -C /opt/framework11/bin package/pnpm \
    && rmdir /tmp && ln -s /trial/tmp /tmp
ENV PATH="/opt/framework11/bin:/usr/bin:/bin"
COPY --chmod=755 audit-linux /opt/framework11/bin/audit
COPY fixture /opt/fixture/
