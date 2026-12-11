FROM php@sha256:28dbee53dc210b9af59656e7fb62aa2243185852e639d5059bf6a354b77ff3fa
COPY --chmod=644 composer.phar /usr/local/lib/zazzles-fixture-composer.phar
RUN printf '%s  %s\n' 564e8ef1c09f08d3e3244b652e61379ee5153a8ea014debce0490ac9f81ec8de /usr/local/lib/zazzles-fixture-composer.phar | sha256sum -c -
COPY --chmod=755 composer-wrapper /usr/local/bin/composer
COPY --chmod=755 audit-linux /usr/local/bin/audit
COPY fixture/ /opt/fixture/
