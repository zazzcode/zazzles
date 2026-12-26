"""Runs each program on all its ways, up to nine decisions, and notes whether the value arrives at the page. See README.md."""
import json
import sys
import warnings

DECISIONS, RUNS, STEPS = 9, 3000, 100
warnings.simplefilter('ignore')


class E(Exception):
    pass


class Endless(BaseException):
    pass


class State:
    tape, position, steps = [], 0, 0
    given = arrives = gave = shown = False


def r():
    """Each round of an endless loop."""
    State.steps += 1
    if State.steps > STEPS:
        raise Endless
    return True


def decide():
    r()
    if State.position < len(State.tape):
        State.position += 1
        return State.tape[State.position - 1]
    if State.position < DECISIONS:
        State.tape.append(0)
        State.position += 1
    return 0


def b():
    return bool(decide())


def x():
    if decide():
        raise E


def n():
    return ([1, 2] if decide() else [1]) if decide() else []


def s():
    return (3 if decide() else 2) if decide() else 1


class w:
    """A with that lets errors through."""
    def __enter__(self):
        pass

    def __exit__(self, kind, *rest):
        return False


class quiet(w):
    """A with that ends errors, as contextlib.suppress does."""
    def __exit__(self, kind, *rest):
        return kind is E


class View:
    def put(self, *rest):
        State.given = State.gave = True
        x()
        return b()

    def show(self, *rest):
        State.shown = True
        State.arrives = State.arrives or State.given
        return b()


def verdict(program):
    names = {'E': E, 'b': b, 'x': x, 'n': n, 's': s, 'r': r, 'w': w, 'quiet': quiet}
    try:
        exec('def run(v, a):\n    ' + program, names)
    except SyntaxError:
        return 'broken'
    State.arrives = State.gave = State.shown = False
    State.tape = []
    for _ in range(RUNS):
        State.position = State.steps = 0
        State.given = False
        try:
            names['run'](View(), 1)
        except (E, Endless):
            pass  # an error ends the program
        while State.tape and State.tape[-1]:
            State.tape.pop()
        if State.arrives or not State.tape:
            break
        State.tape[-1] = 1
    return 'arrives' if State.arrives else 'does not arrive' if State.gave and State.shown else 'a line never runs'


with open(sys.argv[1] + '.json') as file:
    verdicts = [verdict(program) for program in json.load(file)]
with open(sys.argv[1] + '.run', 'w') as file:
    json.dump(verdicts, file)
