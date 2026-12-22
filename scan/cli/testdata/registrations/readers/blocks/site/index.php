<?php

use Slate\App;

$app = new App();

function audit($req) {
    shell_exec('logger user ' . $_GET['user']);
    array_map(function ($row) { shell_exec('logger row ' . $_GET['row']); }, [1]);
}

$app->get('/orders', function ($req) { audit($req); return 'orders'; });
$app->get('/pay', function ($req) { audit($req); return 'paid'; });
