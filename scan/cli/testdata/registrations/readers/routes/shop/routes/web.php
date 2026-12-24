<?php
use App\Http\Middleware\Tenant;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;

Route::get('/orders', function (Request $request) { shell_exec('orders ' . $request->input('q')); })->middleware(Tenant::class);
Route::get('a/{x?}', function (Request $request) { shell_exec('a ' . $request->input('q')); })->middleware(Tenant::class); Route::get('b/{x?}', function (Request $request) { shell_exec('b ' . $request->input('q')); })->middleware(Tenant::class);
