function trace(req) {
  console.log('caller', req.headers.authorization);
}
module.exports = { trace };
