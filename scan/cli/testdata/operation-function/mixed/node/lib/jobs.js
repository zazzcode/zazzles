const { exec } = require('child_process');

function queueJob(name) {
  exec('at now ' + name);
}

module.exports = { queueJob };
