module.exports = function (grunt) {
  require('load-grunt-tasks')(grunt);
  ['grunt-zz-copy'].forEach(function (name) { grunt.loadNpmTasks(name); });
};
