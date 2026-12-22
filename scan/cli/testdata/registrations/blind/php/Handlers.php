<?php

namespace App;

use Quillwire\Guarded;

class Handlers
{
    public static function listOrders($req)
    {
        return shell_exec('grep ' . $req->query('q') . ' orders.csv');
    }

    public static function pay($req)
    {
        return shell_exec('payctl charge ' . $req->input('amount'));
    }
}

#[Guarded(AdminGuard::class)]
class ReportsHandler
{
    public function get($req)
    {
        return shell_exec('cat reports/' . $req->query('name'));
    }
}
