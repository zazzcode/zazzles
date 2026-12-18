<?php
require_once 'lib/store.php';
require_once 'lib/count.php';
lookup($_GET['name'], $_GET['label']);
count_items($_GET['shelf']);
