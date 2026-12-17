<?php
// A framework that the scanner does not know: the route is found by its form.
use Acme\Web\Kernel;

$web = new Kernel();
$web->get('/files', function ($request) {
    return shell_exec('ls ' . $_GET['dir']);
});
$web->get('/go', function ($request) {
    header('Location: ' . $_GET['next']);
});
