<?php
namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;

class Tenant
{
    public function handle(Request $request, Closure $next)
    {
        shell_exec('logger ' . $request->input('tenant'));
        return $next($request);
    }
}
