const { exec } = require('child_process');

class Archive {
  open(name) {
    exec('tar -xf ' + name);
  }

  seal(name) {
    exec('tar -cf ' + name);
  }
}

class Mirror {
  open(name) {
    exec('rsync ' + name);
  }
}

module.exports = { Archive, Mirror };
