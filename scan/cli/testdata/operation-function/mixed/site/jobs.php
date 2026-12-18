<?php
function queue_job($name) {
    system('at now ' . $name);
}

queue_job($_POST['name']);
echo 'ok';
