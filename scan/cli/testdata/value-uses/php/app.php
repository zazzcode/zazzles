<?php
namespace App;

use Hub\Pipeline;
use App\AuthGuard;

$bus = new Pipeline();
$bus->before('App\check_token');
$bus->attach([AuthGuard::class], ['limit' => limit(10)]);
$bus->before([AuthGuard::class, 'check']);
$guard = new AuthGuard();
$bus->after([$guard, 'check']);
$bus->after(fn($req) => $req);

#[Route('/orders')]
class Shop extends AuthGuard
{
    public function list($req)
    {
        return array_map('App\check_token', [$req]);
    }
}
