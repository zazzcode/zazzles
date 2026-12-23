# Proof

[How the remediation agent works](../README.md) · [Shared rules](README.md)

These rules say how the agent shows that a fix works. What must be true before a finding counts as
fixed differs: see [packages](../audit/checking-an-upgrade.md#run-audit-again-before-calling-it-fixed)
and [your own code](../scan/checking-a-repair.md#call-it-fixed-only-after-an-independent-check).

## Run the same test before and after

**What the agent does.** It runs the same test on the old and on the new code. For a weakness, the test
must fail on the old code for the expected reason and pass on the new code. If behavior should stay the
same, the test passes on both. The agent then breaks something on purpose, to see that the test can fail.

**Why.** A test that never failed may not test anything. A crash, a skipped test or a run without
tests is no proof either.

**Example.** A test sends a file name with `../` in it. The old code returns a file from outside the
upload folder. The new code refuses the name.

**In the pull request.** You see both versions, the commands, the failing check from the old code and the
result on the new code.

**Can you change it?** You can choose the test tools and style in your standards. You cannot switch off
the proof.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md)

## Show what stopped the attack

**What the agent does.** It shows that the fix itself stopped the attack. If the fix is inside a
package, it shows that the request still reaches that package. An error or log line can name the code
that refused the attack. Another proof is an ordinary request that differs only in the attack part, if
its effect can be seen. If the fix is a new check in front, or if code was removed, the agent shows that this
is the cause.

**Why.** An attack can fail for the wrong reason, such as a wrong address or a missing login. Then the
weakness is still there.

**Example.** After an upgrade, an attack returns status 500. That alone could be any error. The server
log names the parser of the upgraded package, and that is proof.

**In the pull request.** The text links to the tests and explains the old and the new checks.

**Can you change it?** No.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md)

## Test every new limit

**What the agent does.** Some fixes refuse input or set a limit. The agent sends input over the limit
through your application. The application must handle the error and answer the next normal request. If
it does not, the agent adds the handling.

**Why.** A fix often reports a new error, also in a small update. An error that nobody handles can stop
the whole application.

**Example.** A new version of an upload package refuses more than 1,000 fields. The agent sends 1,001
fields and then an ordinary form. The first gets a clear error, and the second works.

**In the pull request.** Handling that was missing is added in the same draft as the fix.

**Can you change it?** You can say in your preferences what an error response looks like. You cannot
switch off the check.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md)

## Stop when an attack cannot be tested

**What the agent does.** Sometimes an attack test is impossible or not allowed. The agent then stops
trying. It does not rephrase the attack, split it into parts or give it to another agent.

**Why.** Looking for a way around a refusal is not safe, and a test that was never run proves nothing.

**Example.** The agent's own safety rules do not allow it to build the attack from an advisory.

**In the pull request.** The text never says that the attack is blocked. What happens next depends on the
work. An upgrade can use [proof by
version](../audit/checking-an-upgrade.md#accept-proof-by-version-for-upgrades-only). A repair of your own
code or an unsafe setting stays open. Only some findings in your own code allow a [simpler
proof](../scan/checking-a-repair.md#end-with-one-of-three-results).

**Can you change it?** No. Your team can run the missing test itself.

[Instructions for the agent](../../../agent/assets/remediate/references/behavior.md)
