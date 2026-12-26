<?php
// Runs each program on all its ways, up to nine decisions, and notes whether the value arrives at the page. See README.md.
const DECISIONS = 9;
const RUNS = 3000;
const STEPS = 100;
class Endless extends Error {}
class State { static $tape = [], $position = 0, $steps = 0, $given = false, $arrives = false, $gave = false, $shown = false; }
function r() { if (++State::$steps > STEPS) throw new Endless(); return true; } // each round of an endless loop
function decide() {
    r();
    if (State::$position < count(State::$tape)) return State::$tape[State::$position++];
    if (State::$position < DECISIONS) { State::$tape[] = 0; State::$position++; }
    return 0;
}
function b() { return (bool) decide(); }
function x() { if (decide()) throw new Exception('x'); }
function n() { return decide() ? (decide() ? [1, 2] : [1]) : []; }
function s() { return decide() ? (decide() ? 3 : 2) : 1; }
class View {
    function put() { State::$given = State::$gave = true; if (decide()) throw new Exception('put'); return b(); }
    function show() { State::$shown = true; if (State::$given) State::$arrives = true; return b(); }
}
$v = new View();
$out = [];
foreach (json_decode(file_get_contents($argv[1] . '.json')) as $program) {
    try { $run = eval('return function ($v, $a) { ' . $program . ' };'); } catch (Throwable $e) { $out[] = 'broken'; continue; }
    State::$arrives = State::$gave = State::$shown = false;
    State::$tape = [];
    for ($count = 0; $count < RUNS && !State::$arrives; $count++) {
        State::$position = State::$steps = 0;
        State::$given = false;
        try { $run($v, 1); } catch (Throwable $e) { /* an error ends the program */ }
        while (State::$tape && end(State::$tape)) array_pop(State::$tape);
        if (!State::$tape) break;
        State::$tape[count(State::$tape) - 1] = 1;
    }
    $out[] = State::$arrives ? 'arrives' : (State::$gave && State::$shown ? 'does not arrive' : 'a line never runs');
}
file_put_contents($argv[1] . '.run', json_encode($out));
