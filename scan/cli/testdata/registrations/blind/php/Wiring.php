<?php

namespace App;

function install($app)
{
    $app->before([Auth::class, 'rateLimit']);
}
