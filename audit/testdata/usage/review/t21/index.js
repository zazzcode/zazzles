const path = require("path");
const dir = "node_modules";
module.exports = (name) => require(path.join(__dirname, dir, name));
