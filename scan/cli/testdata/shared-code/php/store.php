<?php
function connection() {
    return new PDO('sqlite:items.db');
}

function find_by_name($name) {
    $statement = connection()->prepare('SELECT * FROM items WHERE name = ?');
    $statement->execute([$name]);
    return $statement;
}

function theme_name() {
    $theme = $_COOKIE['theme'];
    return $theme;
}
