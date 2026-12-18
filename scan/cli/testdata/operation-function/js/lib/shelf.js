const { exec } = require('child_process');

exports.index = function (req, res) {
  exec('ls ' + req.query.dir);
  res.end();
};
