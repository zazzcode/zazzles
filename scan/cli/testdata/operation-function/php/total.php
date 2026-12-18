<?php
require_once 'lib/ledger.php';
$ledger = new Ledger();
$ledger->total($_GET['name']);
echo 'ok';
