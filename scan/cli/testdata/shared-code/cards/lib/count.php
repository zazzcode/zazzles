<?php
function count_items($shelf) {
    $statement = (new PDO('sqlite:items.db'))->prepare('SELECT COUNT(*) FROM items WHERE shelf = ?');
    $statement->execute([intval($shelf)]);
    return $statement;
}
