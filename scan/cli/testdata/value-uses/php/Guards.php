<?php
namespace App;

function check_token($req) { return $req; }

class AuthGuard
{
    public function check($req) { return $req; }
}

function limit($n) { return fn($req) => $req; }
