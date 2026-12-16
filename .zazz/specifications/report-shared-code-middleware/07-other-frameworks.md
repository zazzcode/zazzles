# 07 · Middleware in Flask, Django and Symfony

**Outline only.** After [06](06-middleware.md), collect evidence for separate framework decisions.
No implementation, new saved fields or PR is authorized by this outline.

## Goal

Read the same [registration facts](design.md#24-middleware-registrations) on routes and in
the compact packet when supported by a framework. Preserve unrecorded, conditional and
unresolved states. An absent observation says nothing about runtime behavior.

## Questions by framework

| Framework | Forms to inventory in existing evidence | Question before choosing a slice |
| --- | --- | --- |
| Flask | Application and blueprint request hooks, view decorators and factory-created apps | Which boundaries and order are recoverable, and when is a decorator already a wrapper? |
| Django | Project middleware settings, view hooks, URL configuration and decorators | Which settings profile, application and URL binding belong together? Wait for an owner-provided sample. |
| Symfony | Request and controller event listeners, subscribers, priorities and route attributes | Which stages have comparable order, and which depend on environment or service wiring? |

Keep framework vocabulary and binding logic in its adapter. Prefer extending the existing
registration kinds only after demonstrating a precise site and meaning. A lifecycle stage
with different semantics may need its own versioned relation. Do not force it into route order.

## Measure first

For each pinned sample count forms, distinct sites, named and anonymous definitions,
recorded and unresolved applications, entry coverage, ambiguous ordering, overlap with wrapper
records, no-work entries and comparable folder sizes. Manually reconcile a diverse set against
the saved observations. Include a held-out project, single-route selection and multiple roots.
Estimate bytes per actual edge and repeat [00](00-performance.md) for each proposed change.

Recommend a framework separately only when the observation, uncertainty and cost can be
explained to both audiences. A full contract must cover both readers, version migration,
navigation, packet bounds, identical requests and evidence, and adverse examples. Until then
leave the entry field absent.
