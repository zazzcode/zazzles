<?php

use App\Auth;
use App\Handlers;
use App\Ops;
use App\ReportsHandler;
use Quillwire\Ledger;
use Quillwire\Pipeline;

require __DIR__ . '/Auth.php';
require __DIR__ . '/Handlers.php';
require __DIR__ . '/Ops.php';
require __DIR__ . '/Wiring.php';

$router = new Pipeline();
$ledger = new Ledger();

$router->before([Auth::class, 'checkToken']);
$router->after('App\Auth::audit');
$router->onBoot([Ops::class, 'warmCache']);
$ledger->subscribe([Ops::class, 'notifyOps']);

$router->route('/orders', [Handlers::class, 'listOrders']);
$router->route('/pay', [Handlers::class, 'pay'], before: [Auth::class, 'checkLimit']);
$router->mount('/reports', ReportsHandler::class);
$router->route('/echo', function ($req, $res) {
    $out = shell_exec('echo ' . $req->query('msg'));
    $res->afterSend([Auth::class, 'logSent']);
    return $out;
});

App\install($router);
