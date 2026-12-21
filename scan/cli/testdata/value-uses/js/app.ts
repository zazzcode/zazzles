import { Pipeline, Module } from 'hub';
import { checkToken, AuthGuard, limit } from './guards';
import * as guards from './guards';

const bus = new Pipeline();
bus.before(checkToken);
bus.attach([AuthGuard], { limit: limit(10) });
bus.before(guards.checkToken);
bus.before(new AuthGuard().check);
bus.after((req) => req);

@Module({ providers: [AuthGuard] })
export class Shop extends AuthGuard {
  @bus.route('/orders')
  list(req) {
    return [req].map(checkToken);
  }
}
