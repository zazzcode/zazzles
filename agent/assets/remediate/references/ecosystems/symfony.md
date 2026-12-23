# Symfony

Use this card together with [PHP and Composer](composer.md).

Check Flex constraints in `extra.symfony.require`, component compatibility,
bundle support, symfony.lock, recipes and configuration. A plugin-free trial
can miss Flex constraints. Verify the reviewed result in a trusted build with
only approved plugins. Keep recipe and caller changes explicit. Follow the
[Symfony migration guide](https://symfony.com/doc/current/setup/upgrade_major.html)
for deprecations and major upgrades.

Use isolated test services. Verify console boot, `php bin/console lint:container`,
a production cache warmup in a disposable environment, PHPUnit with nonzero
tests, and representative routes including expected denials. Compare results
with the unchanged base. Keep unresolved environment and [CI checks](../ci.md)
visible even if the advisory report is empty.
