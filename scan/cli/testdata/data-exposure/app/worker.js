function onMessage(message) {
  console.log('message', message.headers.authorization);
}
function ready() {}
module.exports = { onMessage, ready };
