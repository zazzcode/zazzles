from hub import Pipeline
from guards import check_token, AuthGuard, limit
import guards

bus = Pipeline()
bus.before(check_token)
bus.attach([AuthGuard], {'limit': limit(10)})
bus.before(guards.check_token)
bus.before(AuthGuard.check)
guard = AuthGuard()
bus.after(guard.check)


@bus.route('/orders')
def list_orders(req):
    return check_token(req)


class Admin(AuthGuard):
    def run(self, req):
        bus.before(self.check)
        return [x for x in map(check_token, req)]
