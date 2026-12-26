# Java recovery delivery

## Goal

Trace one generated replacement credential into a password update and
the message sent by the same handler. Check how the recipient was
chosen. An ordinary notification is outside this claim.

Apply the [common account rules](java-password-hash.md#reading-and-delivery-rules).
Reuse the [account and password receiver proof](java-password-hash.md#password-decision)
for the lookup and update positions only. The [object specifications](java-mass-assignment.md)
and [record specification](java-authorization.md) are pending in
[#729](https://github.com/zazzcode/zazzles/pull/729).

## Decisions

1. Start with one local value used at two operations and one message
   with two distinct argument roles. Before attaching semantics,
   demonstrate the same transfer with three renamed local providers.
   Check the update, recipient, content and terminal operation independently.
   Preserve a located `java_recovery_delivery_unresolved` for a plausible
   unverified delivery. An ordinary message or random value alone does
   not supply a recovery basis. Compare the [PHP reader](../../../scan/internal/langphp/recovery_delivery.go).
   Keep its message identity and recipient distinction. PHP arrays and
   mail defaults cannot establish Java delivery. JS/TS and Python have
   no recovery adapter.
2. Require a void handler with two named String inputs. One identifies
   the account and the other supplies a distinct recipient. Compare
   the transport and external key together. Query keys use exact
   spelling. Header names use case-insensitive comparison. If the two
   inputs coincide, keep `java_recovery_delivery_unresolved` at the
   recipient argument and emit no candidate. A query and a header with
   the same spelling remain distinct. Accept
   only the following six statements in order. Permit `final` locals.
   The method body and required citations must fit the common limits.

   | Statement | Required evidence |
   |---|---|
   | Generate | One String local initialized with Spring Security [KeyGenerators.string](https://docs.spring.io/spring-security/reference/7.0/api/java/org/springframework/security/crypto/keygen/KeyGenerators.html) followed immediately by `generateKey()`. |
   | Update | One `updatePassword` on the verified service. Its arguments are the direct `loadUserByUsername` result and [PasswordEncoder.encode](https://docs.spring.io/spring-security/reference/7.0/api/java/org/springframework/security/crypto/password/PasswordEncoder.html) of that exact local. |
   | Construct | One fresh local [SimpleMailMessage](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/mail/SimpleMailMessage.html), using the empty constructor. |
   | Address | `setTo` on that local with just the other formal. |
   | Populate | `setText` on that local with the generated String. |
   | Send | [MailSender.send](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/mail/MailSender.html) with the same message as its only argument. |

3. Resolve all four service fields, the generator and message type.
   The factory specifies eight bytes from a secure random source.
   Record 64 source bits. Hex encoding adds no source bits. The
   encoded value at the update independently identifies the generated
   String as a replacement credential. This proof says nothing about
   whether the account exists, the update committed, the message
   arrived or the password encoder's storage quality. Exclude multiple
   messages, interleaving, alternate generators, transformed secrets,
   reused objects, another account, other receivers, collection
   recipients, conditional validation and multiple recipients. Keep
   uncertainty visible on unsupported shapes. Never infer validation
   or account ownership from a field name.
4. Emit `recovery_delivery_candidate` at the send. Use
   `RecoveryFacts.SecretSource` at generation, `SecretStrength` equal
   to `csprng` and known `SecretBits` equal to 64. Cite the actuals
   that supply `Recipient` and `Content`. The recipient origin is
   `request_value`, validation `none` and count `one` for the single
   String argument. No storage key, `StoredAt` or collection shape
   is inferred. Supply an empty `SecurityFields` list. Keep separate
   dependencies for the lookup and address, with each actual and use
   cited in order. Record the generated local independently in context
   and the relevant roles. No real secret, network delivery or credential
   operation runs during verification.
5. Bind `java-recovery-mail-v1` to `org.springframework.mail.MailSender`,
   with `MailContract` equal to `api.java-recovery-mail-v1`.
   Select `language.account.java.recovery` and `recovery_delivery`.
   Require `secret_source` at generation and the password update,
   `mail_recipient` at the addressed value, `mail_content` at the
   generated value in the message, `control_flow` at all six statements
   and `sink_binding` at the declarations, imports and actual receivers.
   The questions are `recipient_control`, `validation_coverage` and
   `secret_quality` in that order.
6. Follow the [existing decision table](../../../scan/internal/judge/account.go).
   A claim of complete validation, account binding or weak generation
   contradicts this evidence and needs Review. Request control with no
   or partial validation supports a confirmed problem when the answers
   are consistent. Unsupported conclusions stay in Review. Protected
   is impossible on this shape. A confirmed result concerns delivery.
   Keep it separate from storage and account enumeration.

## Delivery

Follow the [account file map](java-password-hash.md#implementation-files)
and [delivery rules](java-password-hash.md#reading-and-delivery-rules).
Use the following substitutions for this implementation PR. Keep the
other Java account adapters and their guidance unchanged.

| Change | Files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/recovery_delivery.go` and `recovery_delivery_test.go` | Follow the credential, recipient and message through delivery. |
| Add | `scan/internal/guidelines/recovery_delivery_java.md` and `internal/scanreceipt/java_recovery_delivery.go` | Supply guidance and the shared operation check. |
| Add | `java_recovery_delivery_test.go` in `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, plus `agent/cli/scan_java_recovery_delivery_test.go` | Check callers, decisions and both consumers. |
| Edit | `docs/scan/detection-capabilities/weak-password-recovery.md` and the shared pages in the file map | Describe only the supported kind. |

## Acceptance and rollback

Use `JavaRecoveryDelivery` with the [common checks](java-password-hash.md#checks-for-each-account-kind).

1. `TestJavaRecoveryDeliverySource` checks message identity, both input
   orders, generator binding, receiver identity and the update witness.
   Interleave two messages. Replace the generated local on either path.
   Neither variation establishes this delivery. Check identical query
   keys and case-equivalent headers under two different formals. Both
   require the located gap. Accept the same key on different transports.
2. `TestJavaRecoveryDeliverySelection` and `TestJavaRecoveryDeliveryRequest`
   verify the three questions and the inconsistent and supported
   outcomes. Require the correct contract, recipient and content.
3. `TestJavaRecoveryDeliveryEntries` and `TestJavaRecoveryDeliveryGlossary`
   compare mixed callers and the separate recovery language list.
   `TestJavaRecoveryDeliveryReceipts` mutates generation, 63 and 65
   source bits, an unknown size, recipient, count, coverage, account,
   update, message and fabricated protection independently. Also
   collapse two query keys and two case-equivalent header names, updating
   their repeated citations. Preserve the same key across transports. Require
   both readers to reject each change. Check Review and confirmed
   repair separately through export and installed routing.
4. Record measurements and prior comparisons. Roll back this kind if
   either use of the generated value can be substituted, a sibling
   message acquires its evidence or the delivery changes owner.

- [ ] The account, generated value, message and recipient are distinct.
- [ ] Both readers, export, routing, review and CI passed.

## Implementation and review change log

Initial single-message replacement credential contract.

Pass 1 separated recipient identity from the spelling of the two formals.
