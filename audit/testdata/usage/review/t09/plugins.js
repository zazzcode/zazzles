const pkg = require("./package.json");
module.exports = Object.keys(pkg.dependencies).filter((x) => x.startsWith("zzp-")).map(require);
