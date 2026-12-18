<?php
function connection() {
    return new PDO('sqlite:items.db');
}

function lookup($name, $label) {
    $db = connection();
    $db->query("SELECT * FROM items WHERE name = '" . $name . "'");
    $db->query("SELECT * FROM labels WHERE label = '" . $label . "'");
}
