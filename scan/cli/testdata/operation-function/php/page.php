<?php
$db = new PDO('sqlite:ledger.db');
$db->query("SELECT * FROM ledger WHERE name = '" . $_GET['name'] . "'");
$names = array_map(function ($n) use ($db) {
    return $db->query("SELECT * FROM ledger WHERE name = '" . $n . "'");
}, $_GET['names']);
echo 'ok';
