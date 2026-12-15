export function guarded(handler) {
  return async (req, ctx) => {
    return handler(req, ctx);
  };
}
