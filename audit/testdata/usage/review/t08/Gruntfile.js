module.exports = function (grunt) {
  var pkg = grunt.file.readJSON("package.json");
  Object.keys(pkg.dependencies).filter(function (n) { return n.indexOf("grunt-") === 0; }).forEach(grunt.loadNpmTasks);
};
