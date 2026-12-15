export function endpoint(handler) {
  return async (req, ctx) => {
    return handler(req, ctx);
  };
}
