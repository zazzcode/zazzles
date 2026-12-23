<?php

use Slate\App;

$app = new App();

// The line hands over the result: the own code runs once, only /admin brings a value to it.
function limiter($name) {
    shell_exec('ratectl create ' . $name);
    return function ($req, $next) { shell_exec('ratectl hit ' . $_GET['k']); return $next($req); };
}

$app->get('/orders', function ($req) { return 'orders'; })->add(limiter('orders'));
$app->get('/pay', function ($req) { return 'paid'; })->add(limiter('pay'));
$app->get('/admin', function ($req) { limiter($_GET['name']); return 'created'; });
