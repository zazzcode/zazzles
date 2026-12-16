# Strategy cards

[Code Scan handoff](../sources.md) · [Shared code](../shared-code.md)

A Code Scan packet names the card of each item in `finding.strategy.cards`: open the card of the primary
strategy, and an `also` card only when the item needs it. An item without a strategy or card path: read what the
request controls in the code and match it to a pattern below. When none fits, record that and the reason. A strategy is
the pattern to check, not proof of a weakness. This page is generated from the scanner's catalog.

Data layers, for the cards that touch a store: [JavaScript and TypeScript](data-layers-javascript.md),
[Python](data-layers-python.md), [PHP](data-layers-php.md).

## Bind outside values apart from the statement

[`bind-values`](bind-values.md). A value from outside the code is placed inside the text of a query statement.

Selected by:

- `sql_query_candidate`: `request_control` is `statement_text`
- `sql_query_candidate`: `injection_protection` is `vulnerable`, no `request_control` answer
- `sql_query_candidate`: when no other row of the kind matches

## Build query structure in code

[`build-structure-in-code`](build-structure-in-code.md). A value from outside the code supplies query operators, keys, or a whole filter, stage, pipeline or command document.

Selected by:

- `nosql_query_candidate`: `request_control` is `operator`
- `nosql_query_candidate`: `injection_protection` is `vulnerable`, no `request_control` answer
- `nosql_query_candidate`: when no other row of the kind matches

## Constrain the process call

[`constrain-the-process-call`](constrain-the-process-call.md). A value from outside the code reaches a shell command, chooses the program or its shell settings, or becomes an option or code the program acts on.

Selected by:

- `command_execution_candidate`: `shell_syntax_protection` is `vulnerable`
- `command_execution_candidate`: `executable_control` is `unsafe`
- `command_execution_candidate`: `argument_control` is `unsafe`
- `command_execution_candidate`: when no other row of the kind matches

## Contain file paths under a fixed root

[`contain-file-paths`](contain-file-paths.md). A value from outside the code chooses a file path that can leave the intended directory.

Selected by:

- `path_traversal_candidate`: `path_traversal` is `vulnerable`
- `path_traversal_candidate`: when no other row of the kind matches

## Copy only named fields

[`copy-named-fields`](copy-named-fields.md). A value from outside the code chooses which fields or properties a write sets.

Selected by:

- `nosql_query_candidate`: `request_control` is `written_fields`
- `mass_assignment_candidate`: `key_control` is `request_chosen`
- `mass_assignment_candidate`: when no other row of the kind matches

## Encode for the output context

[`encode-for-the-output`](encode-for-the-output.md). Untrusted text reaches browser markup or script without the encoding its context needs.

Selected by:

- `xss_candidate`: `xss_exposure` is `vulnerable`
- `xss_candidate`: when no other row of the kind matches

## Enforce the field policy on the server

[`enforce-the-field-policy`](enforce-the-field-policy.md). A declared rule for a request field is not enforced on the server.

Selected by:

- `input_validation_candidate`: `validation` is `insufficient`
- `input_validation_candidate`: when no other row of the kind matches

## Escape patterns or compare plain values

[`escape-or-compare-patterns`](escape-or-compare-patterns.md). Text from outside the code supplies the syntax of a regular-expression pattern.

Selected by:

- `nosql_query_candidate`: `request_control` is `pattern`

## Keep outside keys away from object prototypes

[`guard-object-keys`](guard-object-keys.md). A key from outside the code reaches a prototype lookup and a later write.

Selected by:

- `prototype_write_candidate`: `prototype_key_control` is `vulnerable`
- `prototype_write_candidate`: when no other row of the kind matches

## Answer the same whether an account exists

[`hide-account-existence`](hide-account-existence.md). A response tells a caller without a login whether an account exists.

Selected by:

- `account_enumeration_candidate`: `existence_disclosure` is `discloses`
- `account_enumeration_candidate`: when no other row of the kind matches

## Keep secrets and personal data out of logs and responses

[`keep-secrets-out-of-output`](keep-secrets-out-of-output.md). Credentials, personal data, sensitive stored fields or internal server state reach a log or a response.

Selected by:

- `authorization_candidate`: code `response_fields`
- `authorization_candidate`: code `data_exposure`
- `log_sink_candidate`: `log_exposure` is `vulnerable`
- `info_exposure_candidate`: `exposure_output` is `internal_state`
- `info_exposure_candidate`: when no other row of the kind matches
- `log_sink_candidate`: when no other row of the kind matches

## Limit records and functions to the caller

[`limit-records-to-the-caller`](limit-records-to-the-caller.md). An ordinary request can act on a record or use a function meant for someone else.

Selected by:

- `authorization_candidate`: `access_adequacy` is `inadequate`
- `authorization_candidate`: when no other row of the kind matches

## Map names to a fixed list

[`map-names-to-a-list`](map-names-to-a-list.md). A value from outside the code chooses a name the code does not list: a field, column, table, collection, database, sort order, projection or keyword.

Selected by:

- `nosql_query_candidate`: `request_control` is `name`
- `sql_query_candidate`: `request_control` is `name`
- `sql_query_candidate`: `injection_protection` is `vulnerable`, no `request_control` answer

## Parse outside bytes as plain data

[`parse-plain-data`](parse-plain-data.md). Bytes from outside the code reach a deserializer that can create objects whose types or behavior the data chooses.

Selected by:

- `deserialization_candidate`: `deserialization_exposure` is `vulnerable`
- `deserialization_candidate`: when no other row of the kind matches

## Protect account recovery

[`protect-account-recovery`](protect-account-recovery.md). A recovery secret can reach a recipient that is not tied to the account, or the secret can be guessed.

Selected by:

- `recovery_delivery_candidate`: `recipient_control` is `request_controlled`
- `recovery_delivery_candidate`: `secret_quality` is `weak`
- `recovery_delivery_candidate`: when no other row of the kind matches

## Keep outside values out of evaluated code and expressions

[`remove-dynamic-code`](remove-dynamic-code.md). A value from outside the code becomes code, a template, a database-side script, or an expression or field path that the database evaluates.

Selected by:

- `nosql_query_candidate`: `request_control` is `expression_text`
- `nosql_query_candidate`: code `interpolated_query_text`
- `code_execution_candidate`: `code_control` is `whole_program` or `inside_string_literal`
- `template_injection_candidate`: `code_control` is `whole_program` or `inside_string_literal`
- `code_execution_candidate`: when no other row of the kind matches
- `template_injection_candidate`: when no other row of the kind matches

## Restrict where outbound requests and redirects go

[`restrict-destination`](restrict-destination.md). A value from outside the code chooses where the server connects or where the browser is sent.

Selected by:

- `ssrf_candidate`: `destination_control` is `full_url` or `host`
- `open_redirect_candidate`: `destination_control` is `full_url` or `host` or `path_only`
- `open_redirect_candidate`: when no other row of the kind matches
- `ssrf_candidate`: when no other row of the kind matches

## Restrict stored upload types and names

[`restrict-stored-files`](restrict-stored-files.md). An upload keeps a type or extension the client chose.

Selected by:

- `file_upload_candidate`: `execution_exposure` is `served_executable`
- `file_upload_candidate`: when no other row of the kind matches

## Secure the deployed setting

[`secure-the-setting`](secure-the-setting.md). A deployed setting weakens the application.

Selected by:

- `configuration_candidate`: `weakness` is `weakens`
- `configuration_candidate`: when no other row of the kind matches

## Store passwords with a slow hash

[`store-passwords-with-a-slow-hash`](store-passwords-with-a-slow-hash.md). A password is stored as a fast digest.

Selected by:

- `password_hash_candidate`: `hash_strength` is `fast_digest`
- `password_hash_candidate`: when no other row of the kind matches
