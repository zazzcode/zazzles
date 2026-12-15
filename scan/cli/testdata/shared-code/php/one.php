<?php
require_once 'store.php';
find_by_name($_GET['name']);
echo '<p>' . theme_name() . '</p>';
