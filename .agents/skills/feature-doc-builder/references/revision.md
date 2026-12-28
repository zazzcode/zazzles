# Update a capability after a release

Start from the current record and compare the shipped change with the
previous promise. Check the released version or owner-confirmed behavior.
A proposal, mockup or open pull request alone cannot prove availability.
Keep unverified behavior marked as such. Use the same key and destination.

## Example of a run comparison

Suppose a release demonstrates the comparison on two completed runs.
The option to choose an arbitrary baseline remains under discussion.

| Section | Before release | After checking the release |
| --- | --- | --- |
| Current behavior | Users open two reports and compare them by hand. | The latest report lists newly failing tests against the previous release. Users can open a failure for details. |
| No earlier release | Unspecified | The report explains that comparison needs a previous release. It still shows the current results. |
| Success measure | A release manager can identify new failures without comparing two lists manually. | Retain the measure. Link the demonstrated journey. Leave adoption or timing claims open without data. |
| Roadmap | Release comparison planned. | Mark that increment shipped. Keep custom baselines proposed and link the decision. |

Use actual evidence for each statement. If the empty state was never tested,
leave it unverified. Preserve the agreed exclusion of root-cause analysis.
Update the index and check the affected flows. Link the relevant release
record without changing its date, scope or ownership.
