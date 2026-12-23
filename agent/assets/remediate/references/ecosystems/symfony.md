# Symfony

Use this card together with [PHP and Composer](composer.md).

Check Flex constraints in `extra.symfony.require`, component compatibility,
bundle support, symfony.lock, recipes and configuration. A plugin-free trial
can miss Flex constraints. Verify the reviewed result in a trusted build with
only approved plugins. Keep recipe and caller changes explicit. Follow the
[Symfony migration guide](https://symfony.com/doc/current/setup/upgrade_major.html)
for deprecations and major upgrades.

For a major upgrade, run these commands on both versions in the production
environment (`APP_ENV=prod APP_DEBUG=0`) and compare the output. Start with
`php bin/console cache:clear` on each version: with an old cache, some of the
others fail or show the old state.

- `php bin/console debug:config`, then `debug:config NAME` for each bundle it lists;
- `php bin/console debug:container` and `debug:container --parameters`;
- `php bin/console debug:router`;
- `php bin/console debug:twig`, which also shows filters that are gone.

Run `php bin/console doctrine:schema:validate` with the new version on a database
that the old version created. This is part of
[comparing the versions](../behavior.md#compare-the-old-and-the-new-version).

Use isolated test services. Verify console boot, `php bin/console lint:container`,
a production cache warmup in a disposable environment, PHPUnit with nonzero
tests, and representative routes including expected denials. Compare results
with the unchanged base. Keep unresolved environment and [CI checks](../ci.md)
visible even if the advisory report is empty.
