<?php

use Quillwire\Relay;

$hub = new Relay();
$hub->attach(function ($req, $next) {
    shell_exec('logger token ' . $_SERVER['HTTP_X_TOKEN']);
    shell_exec('logger client ' . $_SERVER['HTTP_X_CLIENT']);
    return $next($req);
});
$hub->route('/orders', function ($req) { return 'orders'; });
$hub->route('/pay', function ($req) { return 'paid'; });
