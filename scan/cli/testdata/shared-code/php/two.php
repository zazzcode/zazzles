<?php
require_once 'store.php';
find_by_name($_GET['title']);
echo '<div>' . theme_name() . '</div>';
