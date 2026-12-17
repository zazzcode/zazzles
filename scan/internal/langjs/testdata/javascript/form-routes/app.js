// A framework that the scanner does not know: the route is found by its form.
const { exec } = require('child_process');
const acme = require('acme-web');

const web = acme();
web.get('/files', (request, reply) => {
  exec('ls ' + request.query.dir, (err, out) => reply.send(out));
});
web.get('/go', (request, reply) => {
  reply.redirect(request.query.next);
});
