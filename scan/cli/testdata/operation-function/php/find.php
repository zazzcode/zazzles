<?php
require_once 'lib/ledger.php';
ledger_find($_GET['name']);
echo 'ok';
