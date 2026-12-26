"""Write small programs that give a value and show a page, run each of them on all its ways, and compare with the scanner.

It checks scan/internal/parse/page_reach.go and the table of each language. See README.md.
"""
import collections
import concurrent.futures
import itertools
import json
import pathlib
import random
import subprocess
import sys

HERE = pathlib.Path(__file__).parent
SHARDS = 6
RUNNERS = {
    'js': ['node', HERE / 'run.js'],
    'php': ['php', '-d', 'memory_limit=4G', '-d', 'display_errors=0', '-d', 'log_errors=0', HERE / 'run.php'],
    'py': [sys.executable, HERE / 'run.py'],
}

# A line is a word. give and show are the two lines that the check is about. outer_break leaves an outer place: a label, or break 2.
LINES = ['call', 'give', 'show', 'return', 'throw', 'break', 'continue']
BLOCKS = [()] + [(a,) for a in LINES + ['maybe_break']] + [(a, b) for a in ('call', 'give', 'show', 'maybe_break') for b in LINES]
SHORT = [()] + [(a,) for a in LINES + ['return_show', 'outer_break', 'outer_continue']] + [
    ('call', 'return'), ('maybe_break', 'call'), ('give', 'return'), ('give', 'break'), ('give', 'continue'), ('give', 'maybe_break'),
    ('show', 'return'), ('give', 'outer_break')]
# A statement is a tuple: its name, then conditions (c) and blocks (b).
SHAPES = {
    'if': 'cb', 'if_else': 'cbb', 'else_if': 'cbcb', 'while': 'cb', 'do': 'cb', 'endless': 'b', 'for': 'b', 'while_else': 'cbb', 'for_else': 'bb',
    'switch': 'cbb', 'switch_default': 'bb', 'switch_case': 'cbb', 'label': 'b', 'label_while': 'b', 'block': 'b', 'with': 'b', 'with_catch': 'b',
    'try_catch': 'bb', 'try_finally': 'bb', 'try_catch_finally': 'bbb', 'try_else': 'bb', 'try_catch_else': 'bbb', 'colon_if': 'cbb'}
CONDITIONS = ('b', 'give', 'show')


class Unwritable(Exception):
    """The language has no such form."""


def marks(node):
    """The give and show lines of a program, in the order of the tuple."""
    if isinstance(node, str):
        return {'give': 'G', 'show': 'S', 'return_show': 'S'}.get(node, '')
    return ''.join(marks(child) for child in node)


def replaced(node, old, new):
    if isinstance(node, str):
        return new if node == old else node
    return tuple(replaced(child, old, new) for child in node)


def one_level():
    for name, shape in SHAPES.items():
        for parts in itertools.product(*(CONDITIONS if kind == 'c' else BLOCKS for kind in shape)):
            if marks(parts) in ('', 'G', 'S', 'GS') and not (name == 'else_if' and parts[0] != 'b'):
                yield (name, *parts)


def around(statement, wrap):
    """The programs with a statement in a block that wrap closes, and the missing lines inside or outside of it."""
    found = marks(statement)
    if found == 'GS':
        return [(wrap(statement),), (wrap(statement, 'return'),)]
    if found == 'G':
        return [(wrap(statement), 'show'), (wrap(statement, 'return'), 'show'), (wrap(statement, 'show'),)]
    if found == 'S':
        return [('give', wrap(statement)), (wrap('give', statement),)]
    return [('give', wrap(statement, 'show')), ('give', wrap(statement, 'return'), 'show'), (wrap('give', statement, 'show'),),
            (wrap('give', statement, 'return'), 'show')]


def every_program():
    def loop(*lines):
        return ('while', 'b', lines)
    outer = [lambda *lines: ('label', lines), lambda *lines: ('label_while', lines), lambda *lines: ('label_while', (loop(*lines),)),
             lambda *lines: ('label_while', (loop(*lines), 'return'))]
    for statement in one_level():
        found = marks(statement)
        yield from {'GS': [(statement,), (statement, 'return')], 'G': [(statement, 'show')], 'S': [('give', statement)],
                    '': [('give', statement, 'show')]}[found]
        yield from around(statement, loop)
        for near, far in (('break', 'outer_break'), ('continue', 'outer_continue')):
            other = replaced(statement, near, far)
            if other != statement:
                for wrap in outer:
                    yield from around(other, wrap)


def nested_programs(count, choose):
    def statement(inner):
        name = choose.choice(list(SHAPES))
        places = [i for i, kind in enumerate(SHAPES[name]) if kind == 'b']
        place = choose.choice(places)
        return (name, *(inner if i == place else choose.choice(SHORT) if kind == 'b' else choose.choice(('b', 'b', 'b', 'b', 'give', 'show'))
                        for i, kind in enumerate(SHAPES[name])))
    found = set()
    while len(found) < count:
        inner = statement(choose.choice(SHORT))
        for _ in range(choose.choice((1, 1, 2, 2, 3))):
            before = choose.choice(((), (), ('call',), ('give',), ('maybe_break',)))
            behind = choose.choice(((), (), ('return',), ('show',), ('break',), ('continue',), ('throw',), ('show', 'return'), ('outer_break',),
                                    ('outer_continue',)))
            inner = statement(before + (inner,) + behind)
        program = choose.choice(((), ('give',), ())) + (inner,) + choose.choice(((), ('show',), ('show',), ('return',)))
        if marks(program) == 'GS':
            found.add(program)
    return sorted(found, key=repr)


def curly(node, php, loops=0, switches=0, label=''):
    """One line or statement in JavaScript or PHP."""
    give, show = ('$v->put("q",$a)', '$v->show("l")') if php else ('v.put("q",a)', 'v.show("l")')
    inside = loops + switches
    if isinstance(node, str):
        if node in ('break', 'maybe_break', 'continue'):
            word = 'continue' if node == 'continue' else 'break'
            if not (loops or switches and (php or word == 'break')):
                raise Unwritable
            return f'if (b()) {{ {word}; }}' if node == 'maybe_break' else word + ';'
        if node in ('outer_break', 'outer_continue'):
            word = node[6:]
            if php and inside >= 2:
                return f'{word} {inside};'
            if not php and (label == 'loop' or label and word == 'break'):
                return word + ' L;'
            raise Unwritable
        return {'call': 'x();', 'give': give + ';', 'show': show + ';', 'return': 'return;', 'return_show': f'return {show};',
                'throw': 'throw new %s("t");' % ('Exception' if php else 'Error')}[node]

    def block(lines, loops=loops, switches=switches, label=label):
        return '{ ' + ' '.join(curly(line, php, loops, switches, label) for line in lines) + ' }'

    def case(lines):
        return block(lines, switches=switches + 1)[1:-1]

    def final(lines):
        return block(lines, 0, 0) if php else block(lines)  # PHP allows no jump out of a finally
    name, *parts = node
    if SHAPES[name][0] == 'c':
        first = {'b': 'b()', 'give': give, 'show': show}[parts.pop(0)]
    catch = 'catch (Exception $e)' if php else 'catch (e)'
    if name == 'if':
        return f'if ({first}) {block(parts[0])}'
    if name == 'if_else':
        return f'if ({first}) {block(parts[0])} else {block(parts[1])}'
    if name == 'else_if':
        second = {'b': 'b()', 'give': give, 'show': show}[parts[1]]
        return f'if ({first}) {block(parts[0])} {"elseif" if php else "else if"} ({second}) {block(parts[2])}'
    if name == 'colon_if' and php:
        return f'if ({first}): {block(parts[0])[1:-1]}; else: {block(parts[1])[1:-1]} endif;'  # the ; keeps the else from an if in the block
    if name == 'while':
        return f'while ({first}) {block(parts[0], loops + 1)}'
    if name == 'do':
        return f'do {block(parts[0], loops + 1)} while ({first});'
    if name == 'endless':
        return f'for (;; r()) {block(parts[0], loops + 1)}'
    if name == 'for':
        return ('foreach (n() as $i) ' if php else 'for (const i of n()) ') + block(parts[0], loops + 1)
    if name == 'switch':
        return f'switch ({first}) {{ case true: {case(parts[0])} case false: {case(parts[1])} }}'
    if name == 'switch_default':
        return f'switch (s()) {{ default: {case(parts[0])} case 2: {case(parts[1])} }}'
    if name == 'switch_case':
        return f'switch (true) {{ case b(): {case(parts[0])} case {first}: {case(parts[1])} }}'
    if name == 'try_catch':
        return f'try {block(parts[0])} {catch} {block(parts[1])}'
    if name == 'try_finally':
        return f'try {block(parts[0])} finally {final(parts[1])}'
    if name == 'try_catch_finally':
        return f'try {block(parts[0])} {catch} {block(parts[1])} finally {final(parts[2])}'
    if name == 'block':
        return block(parts[0])
    if name == 'label_while' and php:
        return f'while (b()) {block(parts[0], loops + 1)}'
    if name in ('label', 'label_while') and not php and not label:
        if name == 'label':
            return 'L: ' + block(parts[0], label='block')
        return 'L: while (b()) ' + block(parts[0], loops + 1, label='loop')
    raise Unwritable


def python(node, depth=1, loops=0):
    """One line or statement in Python."""
    space = '    ' * depth
    conditions = {'b': 'b()', 'give': "v.put('q',a)", 'show': "v.show('l')"}
    if isinstance(node, str):
        if node in ('break', 'maybe_break', 'continue') and not loops or node.startswith('outer_'):
            raise Unwritable
        return space + {'call': 'x()', 'give': "v.put('q',a)", 'show': "v.show('l')", 'return': 'return', 'return_show': "return v.show('l')",
                        'throw': 'raise E()', 'break': 'break', 'continue': 'continue', 'maybe_break': 'if b(): break'}[node] + '\n'

    def block(head, lines, loops=loops, deeper=0):
        body = ''.join(python(line, depth + 1 + deeper, loops) for line in lines) or space + '    ' * (deeper + 1) + 'pass\n'
        return space + '    ' * deeper + head + ':\n' + body
    name, *parts = node
    if SHAPES[name][0] == 'c':
        first = conditions[parts.pop(0)]
    if name == 'if':
        return block('if ' + first, parts[0])
    if name == 'if_else':
        return block('if ' + first, parts[0]) + block('else', parts[1])
    if name == 'else_if':
        return block('if ' + first, parts[0]) + block('elif ' + conditions[parts[1]], parts[2])
    if name == 'while':
        return block('while ' + first, parts[0], loops + 1)
    if name in ('endless', 'label_while'):
        return block('while r()' if name == 'endless' else 'while b()', parts[0], loops + 1)
    if name == 'while_else':
        return block('while ' + first, parts[0], loops + 1) + block('else', parts[1])
    if name == 'for':
        return block('for i in n()', parts[0], loops + 1)
    if name == 'for_else':
        return block('for i in n()', parts[0], loops + 1) + block('else', parts[1])
    if name == 'switch':
        return f'{space}match {first}:\n' + block('case True', parts[0], deeper=1) + block('case False', parts[1], deeper=1)
    if name == 'switch_default':
        return f'{space}match s():\n' + block('case 1', parts[0], deeper=1) + block('case _', parts[1], deeper=1)
    if name == 'switch_case':
        return f'{space}match s():\n' + block('case 1', parts[0], deeper=1) + block('case 2 if ' + first, parts[1], deeper=1)
    if name in ('with', 'with_catch'):
        return block('with w()' if name == 'with' else 'with quiet()', parts[0])
    if name == 'try_catch':
        return block('try', parts[0]) + block('except E', parts[1])
    if name == 'try_finally':
        return block('try', parts[0]) + block('finally', parts[1])
    if name == 'try_catch_finally':
        return block('try', parts[0]) + block('except E', parts[1]) + block('finally', parts[2])
    if name == 'try_else':
        return block('try', parts[0]) + block('except E', ()) + block('else', parts[1])
    if name == 'try_catch_else':
        return block('try', parts[0]) + block('except E', parts[1]) + block('else', parts[2])
    raise Unwritable


def written(programs, language):
    texts = set()
    for program in programs:
        try:
            if language == 'py':
                text = ''.join(python(line) for line in program).strip()
            else:
                text = ' '.join(curly(line, language == 'php') for line in program)
        except Unwritable:
            continue
        if text.index('put(') < text.index('show('):  # a line behind the page call is no earlier line
            texts.add(text)
    return texts


def write(folder, count, seed):
    every, nested = list(every_program()), nested_programs(count, random.Random(seed))
    jobs = []
    for language, runner in RUNNERS.items():
        first = written(every, language)
        texts = sorted(first) + sorted(written(nested, language) - first)
        print(f'{language}: {len(first)} small programs, {len(texts) - len(first)} nested ones', flush=True)
        for shard in range(SHARDS):
            name = folder / f'{language}.{shard}'
            name.with_suffix(f'.{shard}.json').write_text(json.dumps(texts[shard::SHARDS]))
            jobs.append([*runner, name])
    with concurrent.futures.ThreadPoolExecutor(4) as pool:
        for job, result in zip(jobs, pool.map(lambda job: subprocess.run(job, capture_output=True, text=True), jobs)):
            if result.returncode:
                sys.exit(f'{job[-1]}: {result.stderr[-2000:]}')


def compare(folder):
    wrong = 0
    for language in RUNNERS:
        counts, held = collections.Counter(), []
        for shard in range(SHARDS):
            texts, runs, answers = (json.loads((folder / f'{language}.{shard}.{kind}').read_text()) for kind in ('json', 'run', 'scan'))
            for text, run, answer in zip(texts, runs, answers, strict=True):
                counts[run, answer] += 1
                if run == 'arrives' and answer != 'asked' or run == 'broken':
                    held.append(text)
        print(language, dict(sorted(counts.items())))
        for text in sorted(held, key=len)[:5]:
            print('  WRONG:', text.replace('\n', '\n         '))
        wrong += len(held)
    sys.exit(f'{wrong} wrong' if wrong else 0)


if __name__ == '__main__':
    if len(sys.argv) < 3 or sys.argv[1] not in ('write', 'compare'):
        sys.exit('usage: programs.py write <folder> [nested programs] [seed] | programs.py compare <folder>')
    target = pathlib.Path(sys.argv[2])
    if sys.argv[1] == 'compare':
        compare(target)
    target.mkdir(parents=True, exist_ok=True)
    write(target, int(sys.argv[3]) if len(sys.argv) > 3 else 200000, int(sys.argv[4]) if len(sys.argv) > 4 else 1)
