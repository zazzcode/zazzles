const mysql = require('mysql');
const pool = mysql.createPool({ host: 'localhost' });

function connection() {
  return pool;
}

function findByName(name) {
  return connection().query('SELECT * FROM items WHERE name = ?', [name]);
}

function themeName(req) {
  const theme = req.cookies.theme;
  return theme;
}

module.exports = { connection, findByName, themeName };
