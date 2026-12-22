export function checkToken(req) {
  return req;
}

export class AuthGuard {
  check(req) {
    return req;
  }
}

export const limit = (n) => (req) => req;
