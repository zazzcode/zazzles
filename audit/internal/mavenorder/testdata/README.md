# What Maven's own classes say

`resolver.json`: the order of every pair of 163 version texts, and for 40 requirement texts whether
each is a range and which of the versions it holds. `ResolverAnswers.java.txt` printed them with
`GenericVersionScheme` of maven-resolver-util 1.9.25, the one in Maven 3.9.12, in the image
`maven:3.9.12-eclipse-temurin-25` with `/usr/share/maven/lib/*` on the class path and no network.
The JSON is that output with one row of `<`, `=` and `>` for each version.
