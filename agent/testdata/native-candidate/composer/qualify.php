<?php
declare(strict_types=1);
ini_set('display_errors', 'stderr');

const ROOT = '/opt/fixture';
const EVIDENCE = '/trial/evidence';
const COMPOSER = ['composer', '--no-interaction', '--no-plugins', '--no-scripts'];

function expect(bool $result, string $message): void {
    if (!$result) {
        throw new RuntimeException($message);
    }
}

function readJson(string $path): array {
    return json_decode(file_get_contents($path), true, 512, JSON_THROW_ON_ERROR);
}

function saveJson(string $path, array $doc): void {
    expect(file_put_contents($path, json_encode($doc, JSON_THROW_ON_ERROR)) !== false, "Cannot write $path");
}

function invoke(array $args, string $cwd, array $expected = [0]): string {
    $out = tempnam('/trial/tmp', 'output-');
    $proc = proc_open($args, [0 => ['file', '/dev/null', 'r'], 1 => ['file', $out, 'wb'],
        2 => STDERR], $pipes, $cwd);
    expect(is_resource($proc), 'Cannot start fixture subprocess');
    $status = proc_close($proc);
    expect(in_array($status, $expected, true), implode(' ', $args) . " exited $status");
    try {
        return file_get_contents($out);
    } finally {
        unlink($out);
    }
}

function setup(string $side, string $fixture, string $parent): void {
    expect(mkdir($side) && mkdir("$side/.git"), "Cannot create sealed fixture");
    foreach (['composer.json', 'composer.lock'] as $path) {
        expect(copy("$fixture/$path", "$side/$path"), "Cannot copy $path");
    }
    file_put_contents("$side/.git/HEAD", "$parent\n");
}

function observe(string $source, string $name, ?string $context = null): array {
    $bundle = EVIDENCE . "/$name";
    $args = ['audit', 'run', '--offline', '--no-cache', '--no-input', '--usage-scan', 'off',
        '--target', $source, '--out', $bundle];
    if ($context !== null) {
        array_push($args, '--comparison-context', $context);
    }
    invoke($args, $source);
    $projects = readJson("$bundle/raw/run.json")['projects'];
    expect(count($projects) === 1, 'Unexpected project count');
    $project = $projects[0];
    expect($project['project']['tool']['version'] === '2.11.4', 'Unexpected detector version');
    $passes = $project['passes'];
    expect(array_column($passes, 'scope') === ['all', 'prod'], 'Incomplete Composer scopes');
    $digests = [];
    foreach ($passes as $pass) {
        expect(empty($pass['reason']), 'Failed Composer detector pass');
        $digests[] = hash_file('sha256', "$bundle/" . $pass['input']['path']);
    }
    return [$bundle, $digests];
}

function qualify(string $name, string $package): void {
    $before = EVIDENCE . "/$name-input-before";
    $after = EVIDENCE . "/$name-input-after";
    $parent = str_repeat('8', 40);
    setup($before, ROOT . "/$name", $parent);
    setup($after, ROOT . "/$name", $parent);

    $argv = [...COMPOSER, 'update', $package, '--no-install', '--minimal-changes', '--no-audit'];
    invoke($argv, $after);
    expect(hash_file('sha256', "$before/composer.json") === hash_file('sha256', "$after/composer.json"),
        'The named update changed root constraints');
    $left = readJson("$before/composer.lock");
    $right = readJson("$after/composer.lock");
    expect(count($right['packages']) === 1 && $right['packages'][0]['name'] === $package,
        'Unexpected package movement in a targeted update');
    expect($right['packages'][0]['version'] === ($name === 'symfony' ? '7.4.1' : '1.2.0'),
        'Named update left the target version open');
    foreach (['platform', 'platform-overrides'] as $key) {
        expect(($left[$key] ?? []) == ($right[$key] ?? []), "The named update changed $key");
    }
    // Composer removes the normalized version field when writing a lock.
    $devInventory = static fn(array $packages): array => array_map(
        static function (array $package): array {
            unset($package['version_normalized']);
            return $package;
        },
        $packages,
    );
    expect($devInventory($left['packages-dev']) == $devInventory($right['packages-dev']),
        'The named update changed the development package inventory');
    expect(scandir($before) === scandir($after), 'Unexpected native output');

    $corpus = ROOT . '/corpus.json';
    $hash = hash_file('sha256', $corpus);
    $receipts = [];
    foreach (['before' => $before, 'after' => $after] as $side => $target) {
        [, $passes] = observe($target, "$name-$side-observe");
        foreach (['all', 'prod'] as $i => $scope) {
            $request = [...COMPOSER, 'audit', '--locked', '--format=json'];
            if ($scope === 'prod') {
                $request[] = '--no-dev';
            }
            $receipts[] = ['fixture_sha256' => $hash, 'response_sha256' => $passes[$i],
                'request_sha256' => hash('sha256', json_encode([$request, hash_file('sha256', "$target/composer.lock")]))];
        }
    }
    $context = EVIDENCE . "/$name-declaration.json";
    saveJson($context, [
        'schema' => 'zazzles.audit.comparison-context/v1', 'kind' => 'declaration',
        'lineage' => "$name-fixture", 'baseline_revision' => $parent, 'project_roots' => ['.'],
        'resolver' => ['executable' => 'composer', 'version' => '2.11.4'],
        'runtime' => [['runtime' => 'php 8.6.0', 'platform' => 'linux-arm64']],
        'evidence_origin' => ['class' => 'frozen_fixture', 'feed_fixture' => 'native-composer-fixture',
            'feed_fixture_file' => $corpus, 'feed_fixture_sha256' => $hash, 'receipts' => $receipts],
    ]);
    [$l, $beforePasses] = observe($before, "$name-before", $context);
    [$r, $afterPasses] = observe($after, "$name-after", $context);
    expect([...$beforePasses, ...$afterPasses] === array_column($receipts, 'response_sha256'), 'Unbound detector pass');
    $raw = invoke(['audit', 'compare', '--before', $l, '--after', $r, '--format', 'jsonl'], $after);
    $rows = array_map(fn($line) => json_decode($line, true, 512, JSON_THROW_ON_ERROR), explode("\n", trim($raw)));
    $summary = array_shift($rows);
    expect($summary['binding']['status'] === 'bound', 'Unbound Composer pair');
    $tally = $summary['counts']['record']['whole'];
    expect($tally['cleared'] === 1 && $tally['remaining'] === 1 && $tally['new'] === 0 &&
        $tally['inconclusive'] === 0, 'Unexpected Composer record ledger');
    $cleared = array_values(array_filter($rows, fn($row) => ($row['outcome'] ?? null) === 'cleared' &&
        ($row['subject'] ?? null) === $package && ($row['precision'] ?? null) === 'record'));
    expect(count($cleared) === 1 && str_ends_with($cleared[0]['match_basis'], '+frozen_source'),
        'Expected one frozen-source record clear');
    file_put_contents(EVIDENCE . "/$name-comparison.jsonl", $raw);
    saveJson(EVIDENCE . "/$name-receipt.json", ['recipe' => $argv, 'corpus_sha256' => $hash,
        'comparison_id' => $summary['comparison_id'], 'cleared_row' => $cleared[0]['id']]);
}

foreach (['HOME' => '/trial/home', 'COMPOSER_HOME' => '/trial/composer-home', 'TMPDIR' => '/trial/tmp'] as $key => $value) {
    expect(mkdir($value), "Cannot create $key");
    putenv("$key=$value");
}
expect(mkdir(EVIDENCE), 'Cannot initialize receipt directory');
foreach (readJson(ROOT . '/corpus.json') as $path => $hash) {
    expect(hash_file('sha256', ROOT . "/repository/$path") === $hash, "Changed fixture $path");
}
qualify('composer', 'acme/lib');
qualify('symfony', 'symfony/http-foundation');
$flex = EVIDENCE . '/symfony-flex';
setup($flex, ROOT . '/symfony-flex', str_repeat('8', 40));
$argv = [...COMPOSER, 'update', 'symfony/http-foundation', '--no-install', '--minimal-changes', '--no-audit'];
invoke($argv, $flex);
$lock = readJson("$flex/composer.lock");
$versions = array_column($lock['packages'], 'version', 'name');
expect($versions['symfony/http-foundation'] === '8.0.0', 'Expected plugin-disabled line divergence');
expect($versions['symfony/flex'] === '2.8.0', 'Expected retained Flex declaration');
expect(readJson("$flex/composer.json")['extra']['symfony']['require'] === '7.4.*', 'Changed declared Symfony line');
saveJson(EVIDENCE . '/symfony-flex-hold.json', ['disposition' => 'held', 'reason' => 'flex_equivalence_unknown',
    'declared_line' => '7.4.*', 'plugins_disabled_version' => $versions['symfony/http-foundation'], 'recipe' => $argv]);
fwrite(STDOUT, invoke(['tar', '-cf', '-', '-C', '/trial', 'evidence'], EVIDENCE));
