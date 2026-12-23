<?php

use Slate\App;

// index.php includes this file and a request can open it directly: both run the call below.
// The method is handed over too, so its own function entry reaches the line as a third.
class Panel
{
    public static function show()
    {
        shell_exec('logger panel ' . $_GET['panel']);
    }
}

Panel::show();

$app = new App();
$app->get('/panels', function ($req) { return 'panels'; })->add([Panel::class, 'show']);
