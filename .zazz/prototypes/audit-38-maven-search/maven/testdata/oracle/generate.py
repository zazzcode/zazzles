#!/usr/bin/env python3
"""Writes random Maven projects, and the packages that they need, for the comparison with real Maven.

    generate.py FOLDER SEED [SEED...]

For every seed it writes one project of many modules to FOLDER/cases/fz<SEED>/ and the POMs of its
packages to FOLDER/repo/, in the layout of a Maven repository. The same seed gives the same files.
run-maven.sh then lets Maven print the tree of every module. A seed of 1000 or more gives a dense
project: few packages, so that every module meets the same ones, and all features, more often. A
seed of 2000 or more gives a dense project whose modules inherit from two parents: declarations,
management, imports and the properties that their texts read.

The projects hold what decides a version or a scope in Maven: hard versions and ranges, relocations,
classifiers and types, exclusions, optional dependencies, management with versions, scopes,
exclusions and optional marks, imports, packages that need each other in a circle, and packages
that need a module of the project itself.
"""
import collections
import os
import random
import sys

MODULES = 120   # modules of one project
VERSIONS = ('1.0', '2.0', '3.0')
FEATURES = ('ranges', 'circles', 'relocations', 'files', 'modules', 'imports')


def element(tag, value):
    return f'<{tag}>{value}</{tag}>' if value else ''


def exclusions(names):
    if not names:
        return ''
    parts = ''
    for name in names:
        group, _, artifact = name.partition(':')
        parts += '<exclusion>' + element('groupId', group) + element('artifactId', artifact) + '</exclusion>'
    return '<exclusions>' + parts + '</exclusions>'


def dependency(name, version='', scope='', kind='', classifier='', optional='', excluded=()):
    group, artifact = name.split(':')
    return ('<dependency>' + element('groupId', group) + element('artifactId', artifact) + element('version', version)
            + element('type', kind) + element('classifier', classifier) + element('scope', scope)
            + element('optional', optional) + exclusions(excluded) + '</dependency>')


def project(name, version, dependencies='', management='', packaging='', extra='', parent=''):
    group, artifact = name.split(':')
    text = '<project xmlns="http://maven.apache.org/POM/4.0.0"><modelVersion>4.0.0</modelVersion>' + parent
    text += element('groupId', group) + element('artifactId', artifact) + element('version', version) + element('packaging', packaging)
    if management:
        text += '<dependencyManagement><dependencies>' + management + '</dependencies></dependencyManagement>'
    if dependencies:
        text += '<dependencies>' + dependencies + '</dependencies>'
    return text + extra + '</project>'


def relocation(group, artifact, version):
    return ('<distributionManagement><relocation>' + element('groupId', group) + element('artifactId', artifact)
            + element('version', version) + '</relocation></distributionManagement>')


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, 'w') as out:
        out.write(text)


class Project:
    """One random project and its packages."""

    def __init__(self, folder, seed):
        self.folder, self.seed, self.random = folder, seed, random.Random(seed)
        self.listed = collections.defaultdict(list)
        self.dense = seed >= 1000
        self.count = 14 if self.dense else 40  # packages, each with the versions 1.0, 2.0 and 3.0
        self.often = 3 if self.dense else 1     # how much more often a feature is used
        # What a seed leaves out makes the others easier to read when a tree differs.
        self.features = {name for name in FEATURES if self.dense or self.random.random() < 0.6}
        if seed >= 2000:
            self.features.add('parents')

    def group(self, i):
        return f'f{self.seed}.g{i % 3}'

    def package(self, i):
        return f'{self.group(i)}:p{i}'

    def module(self, i):
        return f'f{self.seed}.m:m{i}'

    def publish(self, name, version, text):
        group, artifact = name.split(':')
        write(f'{self.folder}/repo/{group.replace(".", "/")}/{artifact}/{version}/{artifact}-{version}.pom', text)
        self.listed[name].append(version)

    def version(self, transitive):
        pick = self.random
        if 'ranges' in self.features and pick.random() < (0.10 if transitive else 0.06) * self.often:
            return pick.choice(['[1.0,3.0]', '[2.0,3.0]', '[2.0]', '[1.0]', '[1.0,2.0)', '(1.0,)', '(,2.0]', '[3.0]'])
        return pick.choice(VERSIONS)

    def excluded(self):
        pick = self.random
        if pick.random() >= 0.3:
            return ()
        i = pick.randrange(self.count)
        return [pick.choice([self.package(i), self.package(i), f'{self.group(i)}:*', f'*:p{i}', '*:*'])]

    def file(self):
        """A type and a classifier: mostly the plain JAR."""
        pick = self.random
        if 'files' not in self.features or pick.random() >= 0.12 * self.often:
            return {}
        return pick.choice([{'classifier': 'tests'}, {'kind': 'test-jar'}, {'kind': 'test-jar'}, {'kind': 'war'}, {'kind': 'pom'},
                            {'classifier': 'x'}, {'kind': 'ejb'}, {'kind': 'ejb-client'}])

    def requirement(self, i, transitive):
        pick = self.random
        rare = 0.5 if transitive else 2
        scope = pick.choices(['', 'compile', 'runtime', 'test', 'provided'], [6, 1, 2, rare, rare])[0]
        return dependency(self.package(i), self.version(transitive), scope, optional='true' if pick.random() < 0.1 else '',
                          excluded=self.excluded(), **self.file())

    def managed(self, i):
        """A management entry: mostly a version, sometimes a scope, exclusions or an optional mark."""
        pick = self.random
        version = '' if pick.random() < 0.12 else self.version(False)
        scope = pick.choice(['test', 'provided', 'runtime', 'compile']) if pick.random() < 0.25 else ''
        optional = pick.choice(['true', 'false']) if pick.random() < 0.1 else ''
        return dependency(self.package(i), version, scope, optional=optional, excluded=self.excluded(), **self.file())

    def moved(self, i, version):
        """A relocation to a higher version or to a later package. Maven itself does not survive a
        circle of relocations: its collector calls itself until the stack is full."""
        pick = self.random
        higher = [v for v in VERSIONS if v > version]
        if higher and pick.random() < 0.3:
            return relocation('', '', pick.choice(higher))
        if i + 1 >= self.count:
            return None
        to = pick.randrange(i + 1, self.count)
        return relocation(self.group(to), f'p{to}', pick.choice(VERSIONS) if pick.random() < 0.5 else '')

    def packages(self):
        pick = self.random
        for i in range(self.count):
            for version in VERSIONS:
                moved = self.moved(i, version) if 'relocations' in self.features and pick.random() < 0.06 * self.often else None
                if moved:
                    self.publish(self.package(i), version, project(self.package(i), version, extra=moved))
                    continue
                if 'circles' in self.features:
                    others = pick.sample([j for j in range(self.count) if j != i], pick.choice([0, 1, 1, 2]))
                else:
                    others = pick.sample(range(i + 1, self.count), min(self.count - i - 1, pick.choice([0, 1, 2, 2, 3])))
                needs = ''.join(self.requirement(j, True) for j in others)
                if 'modules' in self.features and pick.random() < 0.04:
                    needs += dependency(self.module(pick.randrange(MODULES)), pick.choice(['1', '1', '0.9']))
                # Maven does not apply the management of a package to what the package brings in.
                management = self.managed(pick.randrange(self.count)) if pick.random() < 0.05 else ''
                self.publish(self.package(i), version, project(self.package(i), version, needs, management))
        for i in range(MODULES):
            self.publish(self.module(i), '0.9', project(self.module(i), '0.9', self.requirement(pick.randrange(self.count), True)))
        for b in range(3):
            entries = ''.join(self.managed(j) for j in pick.sample(range(self.count), 6))
            self.publish(f'f{self.seed}.b:bom{b}', '1.0', project(f'f{self.seed}.b:bom{b}', '1.0', management=entries, packaging='pom'))

    def modules(self):
        pick = self.random
        files = {}
        # With parents, the first packages are managed by the root only, each with a version, so
        # that a declaration without a version always finds one: Maven refuses a whole project
        # for one module without it.
        inherited = 4 if 'parents' in self.features else 0
        for m in range(MODULES):
            needs = ''.join(self.requirement(j, False) for j in pick.sample(range(self.count), pick.choice([1, 2, 3, 4, 6])))
            management = ''.join(self.managed(j) for j in pick.sample(range(inherited, self.count), pick.choice([0, 0, 2, 5])))
            if 'imports' in self.features and pick.random() < 0.3:
                management += dependency(f'f{self.seed}.b:bom{pick.randrange(3)}', '1.0', 'import', 'pom')
            if pick.random() < 0.05:
                management += self.managed(pick.randrange(inherited, self.count))  # perhaps a second entry for one package
            parent = ''
            if inherited:
                parent = self.parent_of(pick.choice(['root', 'root', 'mid', 'mid', '']))
                if parent and pick.random() < 0.5:
                    needs += dependency(self.package(pick.randrange(inherited)), '', pick.choice(['', '', 'test', 'runtime']))
                if parent and pick.random() < 0.3:
                    needs += dependency(self.package(pick.randrange(self.count)), '${v.one}')
            files[f'm{m}'] = project(self.module(m), '1', needs, management, parent=parent)
        listed = ''.join(element('module', name) for name in files)
        if inherited:
            # The root holds what every heir gets; mid inherits from it and adds to it.
            listed += element('module', 'mid')
            entries = ''.join(dependency(self.package(j), pick.choice(VERSIONS), pick.choice(['', '', 'runtime']),
                                         excluded=self.excluded()) for j in range(inherited))
            entries += ''.join(self.managed(j) for j in range(inherited, self.count))
            entries += dependency(f'f{self.seed}.b:bom0', '1.0', 'import', 'pom') + self.managed(pick.randrange(inherited, self.count))
            write(f'{self.folder}/cases/fz{self.seed}/pom.xml', project(
                f'f{self.seed}.m:root', '1', self.requirement(pick.randrange(self.count), False), entries, packaging='pom',
                extra='<properties><v.one>1.0</v.one></properties><modules>' + listed + '</modules>'))
            entries = ''.join(self.managed(j) for j in pick.sample(range(inherited, self.count), 4))
            entries += dependency(f'f{self.seed}.b:bom1', '1.0', 'import', 'pom')
            write(f'{self.folder}/cases/fz{self.seed}/mid/pom.xml', project(
                f'f{self.seed}.m:mid', '1', self.requirement(pick.randrange(self.count), False), entries, packaging='pom',
                extra='<properties><v.one>2.0</v.one></properties>', parent=self.parent_of('root')))
        else:
            write(f'{self.folder}/cases/fz{self.seed}/pom.xml',
                  project(f'f{self.seed}.m:root', '1', packaging='pom', extra='<modules>' + listed + '</modules>'))
        for name, text in files.items():
            write(f'{self.folder}/cases/fz{self.seed}/{name}/pom.xml', text)

    def parent_of(self, name):
        """The reference to a parent of the project: the root, which is where Maven looks, or mid."""
        if not name:
            return ''
        path = '' if name == 'root' else '<relativePath>../mid/pom.xml</relativePath>'
        return (f'<parent><groupId>f{self.seed}.m</groupId><artifactId>{name}</artifactId><version>1</version>'
                + path + '</parent>')

    def lists(self):
        """The lists of versions, under the names that a registry and a local repository use."""
        for name, versions in self.listed.items():
            group, artifact = name.split(':')
            text = (f'<metadata><groupId>{group}</groupId><artifactId>{artifact}</artifactId><versioning>'
                    + element('latest', versions[-1]) + element('release', versions[-1])
                    + '<versions>' + ''.join(element('version', v) for v in versions) + '</versions></versioning></metadata>')
            for file in ('maven-metadata.xml', 'maven-metadata-local.xml'):
                write(f'{self.folder}/repo/{group.replace(".", "/")}/{artifact}/{file}', text)


if __name__ == '__main__':
    for seed in sys.argv[2:]:
        made = Project(sys.argv[1], int(seed))
        made.packages()
        made.modules()
        made.lists()
        print(f'fz{seed}: {MODULES} modules, {" ".join(sorted(made.features)) or "no feature"}')
