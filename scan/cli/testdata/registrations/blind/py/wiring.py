from auth import rate_limit


def install(app):
    app.before(rate_limit)
