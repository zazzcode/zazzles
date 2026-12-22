<?php

namespace App;

class Ops
{
    public static function warmCache()
    {
        shell_exec('cachectl warm');
    }

    public static function notifyOps($event)
    {
        shell_exec('notify-ops ' . $event->text);
    }
}
