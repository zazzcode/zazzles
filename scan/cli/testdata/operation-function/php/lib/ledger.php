<?php
function ledger_find($name) {
    $db = new PDO('sqlite:ledger.db');
    return $db->query("SELECT * FROM ledger WHERE name = '" . $name . "'");
}

class Ledger {
    public function total($name) {
        $db = new PDO('sqlite:ledger.db');
        return $db->query("SELECT SUM(amount) FROM ledger WHERE name = '" . $name . "'");
    }
}
