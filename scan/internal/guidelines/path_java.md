id: zazzles.path.java
version: 1
languages: java

# Java path traversal guidelines

Judge one file read in the supplied HTTP invocation under the declared POSIX assumption.

## Posture

Trace the named query or header value to the effective file operand. Match the actual argument to the
formal parameter at the supplied call site. A different caller of the same helper supplies its own values.

## Operations

In `java.nio.file.Files.readString(java.nio.file.Path.of(value))`, argument zero of `readString` is
the file to read. The single string passed to `Path.of` supplies its path on the default filesystem.
Creating a path object does not restrict it to a trusted directory. The single-argument read uses UTF-8.

## Containment

Look for a finite trusted choice or a check on the same final value that rejects paths outside the trusted
directory before the read. A bare text prefix can also match a sibling directory. A conversion to `Path`,
normalization alone or catching a read exception establishes no containment.

## Symbolic links and platform

POSIX is an assumption. The source does not establish the installed filesystem provider, working directory,
link targets, permissions or changes between checking a name and opening a file.

## Protection coverage

Require a supported control on every relevant path before reporting protection. An unknown guard, omitted
argument or unresolved helper leaves the affected path uncertain. Check each input independently.

## Do not claim

Do not infer file contents, runtime access, file writes, an archive operation or a resolved real path.
Do not transfer a check from a different argument or invocation.
