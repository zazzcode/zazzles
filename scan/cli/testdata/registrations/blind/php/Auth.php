<?php

namespace App;

class Auth
{
    public static function checkToken($req)
    {
        return $req->header('X-Token') === 's3cret';
    }

    public static function checkLimit($req)
    {
        return (int) $req->input('amount') < 1000;
    }

    public static function audit($req)
    {
        shell_exec('logger visited ' . $req->path());
    }

    public static function rateLimit($req)
    {
        shell_exec('ratectl hit ' . $req->header('X-Client'));
    }

    public static function logSent($res)
    {
        error_log('sent ' . $res->status());
    }
}

class AdminGuard
{
    public function check($req)
    {
        return $req->user()->role === 'admin';
    }
}
