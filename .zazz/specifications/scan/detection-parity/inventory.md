# Detection parity: inventory of what each language recognizes

Factual basis for the parity package. Read from `origin/stage` at `d644a960` (2026-12-15). All paths are under
`scan/internal/`. A cell says **yes**, **partly** or **no**, and the file and line that decides it. "Not verified" marks a
statement I did not prove from code. No sample application, answer key, result table or scan report was read.

Python is absent from the `Languages` of the `nosql`, `exposure`, `mass-assignment`, `authorization`, `account` and
`configuration` families (`analysispacks/families.go:133-196`). `langpy` has no file for any of those families; every
Python "no" below rests on that and on a search of `langpy` for the forms named.

## 1. Family tables

### 1.1 Weak password hashing

| Form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Digest operations | yes: `crypto.createHash` md5, sha1, sha224, sha256, sha384, sha512 in a `.update().digest()` chain; `createHmac` with a literal key (`langjs/account.go:26,67-104`) | no | yes: `md5`, `sha1`, `crc32`, `hash`/`hash_hmac` with a literal algorithm; `crypt`, `hash_pbkdf2` with gap `password_digest_unmodeled` (`langphp/password_hash.go:30-47`) |
| Digest followed through a helper | partly: one helper function that returns the chain (`langjs/account.go:148-180`) | no | yes, through the flow's `digest` side fact (`langphp/values.go:133,138-172`) |
| Stateful hasher (`h.update(x)` in separate statements) | no: chain only (`langjs/account.go:67-104`) | no | not applicable |
| Basis: model attribute | yes: Sequelize `setDataValue`, Mongoose schema `set` option (`langjs/account.go:213-229`) | no | yes: census `credential` field (`langphp/password_hash.go:109-127`) |
| Basis: SQL column compared with the digest | partly: only a template string `col = '${…}'` in a call named `query`, `run`, `all`, `get`, `exec`, `execute` or `raw` (`langjs/account.go:27,231-236,283-327`) | no | no: a digest inside a `SELECT` is not a basis; the fixture test expects no record for that form (`langphp/password_hash_test.go`, case PH-11, entry `FILE /signin.php`) |
| Basis: digest of a request value written to a column a `SELECT` compares | no | no | yes, plain PHP only, own regexes (`langphp/account_plain.go:124-154,299-318`) |
| Basis: framework hasher configuration | no | no (Django `PASSWORD_HASHERS` not read) | yes: Symfony `security.password_hashers` (`langphp/password_hash.go:174-235`, list `analysispacks/account.go:33-40`) |
| Basis: hasher class | no | no | yes: Symfony `PasswordHasherInterface` / legacy (`langphp/password_hash.go:182-210`) |
| Concatenated SQL or bound parameter | no | no | no |
| Record with no HTTP entry | gap `password_hash_entry_missing`, else first HTTP entry (`langjs/account.go:330-345`) | not applicable | login entry, else first project entry (`langphp/password_hash.go:181-185`, `:239-281`) |

### 1.2 Information exposure

| Form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Error-page middleware | yes: `errorhandler` passed to `app.use` or a route (`langjs/exposure.go:66-71`) | no | not applicable |
| API documentation renderer | yes: `swagger-ui-express.setup`, own protocol (`langjs/exposure.go:72-73`, `analysispacks/exposure.go:9-15`) | no | no |
| Metrics endpoint | yes: prom-client `register.metrics()` (`langjs/exposure.go:113`) | no | not applicable |
| Configuration dump | not applicable | no | yes: `phpinfo`, `ini_get_all`, `get_defined_constants` (`langphp/exposure.go:34-42`, `:105-111`) |
| Whole environment in a response | partly: `process.env` only as the whole first argument of `send`, `end`, `json`, `jsonp`, `write` (`langjs/exposure.go:29,78-99,126`) | no (Python reads single `os.environ` keys only as configuration values, `langpy/calls.go:25`, `langpy/values.go:273`) | yes: `getenv()` with no argument, `$_SERVER`, `$_ENV` (`langphp/exposure.go:83-85,97-101`) |
| Runtime state in a response | partly: `process.memoryUsage`/`cpuUsage`/`resourceUsage`, `process.versions`, whole body only (`langjs/exposure.go:31,115,128`) | no | yes: `php_uname`, `phpversion`, `$GLOBALS`, `get_defined_vars` (`langphp/exposure.go:87,101,108`) |
| Stack trace | partly: `err.stack` of a `catch` parameter, whole body only (`langjs/exposure.go:130`) | no | partly: `debug_print_backtrace` only (`langphp/exposure.go:43`); `getTraceAsString` not read |
| Value nested in an object, array or template | no: `stateOperand` reads the argument node itself (`langjs/exposure.go:100-134`) | no | partly: the `diagnostic` side fact survives joins and concatenation (`langphp/values.go:143-172`); arrays and `json_encode` not verified |
| JSON response sinks | `res.json` (whole body) | no | no: no `JsonResponse` anywhere in `langphp`; sinks are `echo`/`print`, `Response`, `setContent`, Twig (`langphp/flow.go:527`, `calls.go:335`, `symfony_controller.go:38,88`, `twig.go:382`) |
| Environment guard recorded | yes: `process.env.NODE_ENV`, `app.get('env')` (`langjs/exposure.go:217-270`) | no | yes: dominating branch, false-branch and configuration preconditions, an earlier throwing `if` (`langphp/exposure.go` `recordExposure`, `throwingGuards`) |

### 1.3 Configuration

| Check / form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Session cookie flags in source | yes: `express-session` `cookie` option, `cookie-session` options, literal `false` or a constant (`langjs/configuration.go:118-145`) | no | yes: `ini_set`, `session_set_cookie_params`, `setcookie(session_name())`, variable flags from reaching writes (`langphp/configuration_cookies.go:20-160`) |
| Session cookie flags in framework or server files | not applicable | no (Flask config, Django settings not read) | yes: Symfony `framework.yaml`, `php.ini` (`langphp/configuration_symfony.go:103-147`, `configuration_deploy.go:246-292`) |
| `session_authenticated` joined fact | no: JS cookie records join `session_middleware` and `deployed_file` only (`langjs/configuration.go:136-141,203-207`) | no | yes (`langphp/configuration.go:396-401`) |
| Debug enabled | no setting in Express core | no (`app.run(debug=True)`, `DEBUG`, `FastAPI(debug=True)` not read) | yes: deployed `.env` `APP_DEBUG`/`APP_ENV`, `display_errors`, `web_profiler` (`langphp/configuration_deploy.go:226-245`, `configuration_symfony.go:149-170`) |
| CSRF switched off | no | no | yes: `framework.csrf_protection: false` (`langphp/configuration_symfony.go:171-174`) |
| Directory listing | yes: `serve-index` (`langjs/configuration.go:53,71-108`) | no | yes: Apache `Options Indexes`, nginx `autoindex` (`langphp/configuration_deploy.go:31-73`) |
| Deployment files (Dockerfile, Apache, nginx, cron) | no: the readers run only from `phpSet` | no | yes (`langphp/configuration.go:18-34`, `configuration_deploy.go`, `configuration_schedule.go:27`) |
| Remote include | not applicable | not applicable | yes: `php.ini` `allow_url_include` |

### 1.4 NoSQL

| Form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| MongoDB through Mongoose | yes: contracts `mongoose-*` (`analysispacks/nosql.go:8,40-47`) | no | no |
| MongoDB, native driver by package origin | yes: npm `mongodb`, contract `mongodb-document-query-v1` (`analysispacks/nosql.go:16,29-42`, `langjs/package_origin.go`) | no (PyMongo) | no (`mongodb/mongodb`) |
| MarsDB, Prisma filter objects | yes | not applicable | not applicable |
| Family languages | JavaScript, TypeScript only (`analysispacks/families.go:133-134`) | | |

The MongoDB contract says "reached through the native Node.js driver (npm package mongodb)" (`analysispacks/nosql.go:31`).
Entry notes exist for `nextjs-pages`, `nextjs`, `express` only (`judge/document_operation.go:51-55`).

### 1.5 Missing authorization

| Form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Entry access model | partly: Express middleware chain (`langjs/express_access.go`); the producer skips other frameworks (`langjs/authorization.go:67`) | no: no `Access` is set in `langpy` | yes: Symfony firewall, `access_control`, attributes, voters as gaps (`langphp/symfony_access.go`, `symfony_access_attr.go`); plain PHP none |
| ORM write on a request-selected record | yes: Sequelize static `update`/`destroy`/`increment`/`decrement` with `where`; instance `update`/`destroy`/`save` after `findByPk`/`findOne` (`langjs/authorization.go:109-205`) | no | yes: Doctrine entity property writes and removes (`langphp/authorization.go:189-218`) |
| Mongo-style collection write | partly: `update`/`remove` only, and only on a call the nosql family recorded (`langjs/authorization.go:123-132`) | no | no |
| Read of an owned record sent in a response | partly: Sequelize/Mongoose finder on a model owned through `belongsTo`/`ref` to the account model, result bound to a name (`langjs/authorization_reads.go:60,111,298`) | no | partly: census fields in an output (`langphp/authorization.go:244`) |
| Raw SQL | no | no | partly: `UPDATE`/`DELETE` with `WHERE col = <request>`; `$_SESSION` part is a `query_scope` guard; `SELECT`, `INSERT`, bound parameters and non-`=` comparisons not read (`langphp/authorization_plain.go:17-110`) |
| File write or delete | no | no | yes (`langphp/authorization.go:219`) |
| Address check as sole guard | no | no | yes (`langphp/address_trust.go`) |
| Credential fields in related response records | yes: Sequelize, Prisma, Mongoose (`langjs/response_disclosure*.go`) | no | no |
| Shared-record participation | yes (`langjs/authorization_participation.go`) | no | no |
| In-memory stores | no | no | no |

### 1.6 Mass assignment

| Form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Whole request bag into an ORM write | yes: Sequelize `create`/`build`/`bulkCreate`/`update`/`set`, Mongoose `new`/`create`/`findByIdAndUpdate`/`updateOne`, `Object.assign` on a model instance (`langjs/mass_assignment.go:153-297`) | no | yes: dynamic setter call, `PropertyAccessor::setValue`, reflection writes; form, serializer and payload mapping with a gap (`langphp/mass_assignment.go:99-264`) |
| `$obj->$k = $v` / request key loop | no | no | yes: `foreach` key over a whole bag (`langphp/mass_assignment.go:35-49,274`) |
| Key allow-list guard | yes: literal `fields` option (`langjs/mass_assignment.go:327`) | no | yes: `array_intersect_key` with literal keys (`langphp/mass_assignment.go:53-93`); dominating `in_array` and `property_exists` per the analysis guide, code location not verified |
| Security-field census | partly: `credential`, `name_hint`, `owner_reference` (`langjs/mass_assignment.go:126`, `langjs/owner_reference.go`) | no | yes: `credential`, `login_identifier`, `role_source`, `name_hint` (`langphp/security_fields.go`) |
| Prisma `data:` from the request | no | not applicable | not applicable |
| Raw SQL with request keys as columns | no | no | no |
| Plain object or in-memory record | no: needs a verified model | no | partly: plain PHP targets carry name hints only (`docs/scan/analysis/mass-assignment.md`, census section; code not re-read) |

### 1.7 Account enumeration

| Form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| ORM finder on an entry with no login | partly: Sequelize/Mongoose `findOne`/`findAll`/`findByPk`/`find`, Express access `none`, result bound by `const`, primary-key-only lookups excluded (`langjs/enumeration.go:21,32-103,249-302`) | no | yes: Symfony finder on an account class (`langphp/account_enumeration.go:14-60`) |
| Raw SQL `SELECT` on a credential table | no | no | yes, plain PHP (`langphp/account_plain.go:267`) |
| Login excluded | yes (`langjs/enumeration.go:330`) | no | yes |
| Response forms | partly: status and argument text (`langjs/enumeration.go:505-550`) | no | yes: flash, body, status, redirect, template, exception, `header('Location')`, `die` (`langphp/branch_responses.go`) |

### 1.8 Weak password recovery

| Form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Secret sources and bits | no | no | yes (`langphp/recovery_delivery.go:80-260`) |
| Mail sinks | no | no | yes: Symfony Mailer, `mail()` (`langphp/mailer.go:45-148`) |
| Contract accepted by policy | no: `accountContractOK` accepts only `symfony-mailer-v1`, `php-mail-v1` (`judge/account.go:65-75`) | no | yes |

### 1.9 Flow basics (short)

| Form | JavaScript / TypeScript | Python | PHP |
| --- | --- | --- | --- |
| HTTP entry discovery | yes: Express, Next.js, Node `http`, GraphQL, gRPC (`langjs/routes.go`, `next_*.go`, `node_http.go`, `graphql_entries.go`, `grpc_entries.go`) | partly: Flask, Blueprint, FastAPI, APIRouter, flask_restx on module-level receivers; Django `path`/`re_path`/`url` only when the view is in the URL module (`langpy/entry_adapters.go:89-97`); Bottle only `app.route(path, method, callback)`, no decorators (`langpy/entry_adapters.go:114-133`). An application built in a function and Flask `add_url_rule` give none (checked offline, 2026-12-15) | yes: served files `FILE /<path>` (`langphp/entries.go:66`), Symfony routes (`symfony_routes.go`) |
| Calls into other modules | yes: imports and CommonJS (`langjs/modules.go:266-395`, `commonjs.go`); member calls on imported module objects since pull request 231 (`langjs/module_members.go`) | yes (`langpy/modules.go`) | yes: includes (`langphp/includes.go`) |
| Helper depth and the limit | depth 3 and a budget; at the limit a closed summary or witness, else gap `helper_call_limit` (`langjs/helper_flow.go:65-80`) | depth 3, work 24; at the limit a summary or witness, else arguments combined, protection `unknown`, gap `work_limit` (`langpy/calls.go:229-244`) | depth 4, work 256 per entry; same fallback, gap `work_limit` (`langphp/calls.go:731-760`) |
| `switch` / `match` | yes: each case body run (`langjs/flow.go:391-410`) | no: no case for `match_statement`; it falls to `evalChildren` (`langpy/control.go:84-85`); not verified what that walks | partly: `switch` yes (`langphp/control.go:212`, `switchStatement`); `match` expression has no case in `langphp` (not verified how it evaluates) |
| Object fields at a branch join | yes (`langjs/conditional_flow.go:291-320`) | yes, to depth 8 (`langpy/join.go:24-44`) | partly: `phpJoin` merges deps and literals only (`langphp/values.go:290-310`); whether `fields` survive is not verified |
| Callbacks and values passed as functions | partly: object-literal handlers (`langjs/modules.go:397-441`), closed summaries | partly: a decorated local callback records gap `python_callback_unresolved` (`langpy/control.go:74-79`); `threading.Thread` targets run on `start()` (`langpy/flow.go:40-41`) | not verified |
| Reply body of another web service as a source | no (per the parity working page; not re-verified) | yes per the parity working page; outbound calls are recognized at `langpy/calls.go:325-335`, the source binding itself not verified | no (same page) |
| URL fetch by functions of the language | `fetch`, Node `http` (contracts in `analysispacks/ssrf.go:24`) | `urllib` and the outbound clients of `langpy/calls.go:325-335` | Symfony projects only: `symfonyURLBuiltin` returns when the project is not Symfony (`langphp/php_url_open.go:21`); plain `file_get_contents` and `curl_init` give no SSRF record (checked offline, 2026-12-15) |
| Model declared by a call | Sequelize class with `init` and `mongoose.model(...)` are models; `sequelize.define(...)` is not, so it gives no authorization and no mass assignment record (`langjs/xss_storage.go:268-343`, checked offline, 2026-12-15) | not read | not a form |
| File-name-only controls | `path.basename` not recognized (not found in `langjs/path*.go`) | `os.path.basename` is a pass-through path call, not a control (`langpy/path.go:25`); `werkzeug.utils.secure_filename` is a control (`langpy/path.go:233-241`) | `basename` recognized (`langphp/calls.go:189`) |

## 2. Analysis kind, questions, policy and evidence per family

| Family | Kind | Protocol | Questions and choices | Policy | Evidence the model gets |
| --- | --- | --- | --- | --- | --- |
| Weak password hashing | `password_hash_candidate` | `account-components-v2` (`analysispacks/account.go:7`) | `password_input`: password, not_password, unknown; `hash_strength`: fast_digest, adaptive, unknown (`analysispacks/account.go:87-98,147-160`) | `passwordHashPolicy` (`judge/account.go:183`): adaptive contradicts a single fast digest; Protected only for not_password (no longer, S2); Confirmed for password + fast_digest | `algorithm`, `basis`, `basis_evidence`, `salted`, `iterated`, `hasher_class`, `security_fields` (`judge/account.go` `wirePasswordHash`); the operation contract text (`analysispacks/account.go:55-70`); instruction in `judge/client.go:321` |
| Account enumeration | `account_enumeration_candidate` | same | `response_difference`: distinguishable, indistinguishable, unknown; `existence_disclosure`: discloses, does_not_disclose, unknown | `enumerationPolicy` (`judge/account.go:93`): Protected for indistinguishable or does_not_disclose; blockers `response_unresolved` and access gaps | lookup class, method, criteria fields, branch, found and not-found lists, security fields, entry access (`judge/account.go` `wireEnumeration`; Express with no access record is sent as `none`) |
| Weak recovery | `recovery_delivery_candidate` | same | `recipient_control`; `validation_coverage`: none, partial, complete, unknown; `secret_quality`: adequate, weak, unknown | `recoveryPolicy` (`judge/account.go:149`), contradictions with recorded strength, bits below 64 and recipient origin | secret source, strength, bits, recipient and origin, validation, count, shape uses, content, mail contract (`wireRecovery`) |
| Information exposure | `info_exposure_candidate` | `exposure-components-v1`; `exposure-rendered-document-v1` for documentation (`analysispacks/exposure.go:6-15`) | `exposure_output`: internal_state, benign, unknown; `exposure_reach`: reachable, restricted, unknown (`analysispacks/exposure.go:51-95`) | `applyExposurePolicy` (`judge/exposure.go:12`); accepts only contracts `php-diagnostic-output-v1` and `node-diagnostic-output-v1` (`:23`); Protected for benign, or restricted with a recorded guard | operation, subject, flag, `entry_served`, guards; the contract text (`analysispacks/exposure.go:34-46`) |
| Configuration | `configuration_candidate` | `configuration-components-v7`; `configuration-listing-disclosure-v1` for listings (`analysispacks/configuration.go:10-19`) | `setting_effect`: in_effect, not_in_effect, unknown; `weakness`: weakens, benign, unknown; `mitigation`: none, adequate, inadequate, unknown (`analysispacks/configuration.go:29-75`) | `applyConfigurationPolicy` (`judge/configuration.go:10`); Protected for not_in_effect, benign, or adequate with a recorded mitigation | the whole `ConfigurationFacts` (`judge/configuration.go` `wireConfiguration`); an instruction that defines every joined kind and appends `ConfigurationCheckEffect(check)` (`judge/client.go:346`, `analysispacks/configuration.go:80-98`) |
| NoSQL, native MongoDB | `nosql_query_candidate` with contract `mongodb-document-query-v1` | `document-operation-v3` (`analysispacks/nosql.go`) | `operation`: database_query, stores_document, not_database_operation, cannot_tell; `request_control`: operator, expression_text, pattern, name, written_fields, data_only, cannot_tell (`analysispacks/nosql.go:107-120`) | `applyDocumentPolicy` (`judge/document_operation.go:196`); Protected needs data_only at 0.95 or more (`:21`) | the call, `receiver_path` from the import, request values, handler and helper source, definitions, scanner facts, query-language notes, entry notes (`judge/document_operation.go:36-55`) |
| NoSQL, other contracts | same kind | `nosql-components-v2` (`analysispacks/families.go:15`) | base questions plus `injection_protection` and five coverage questions (`analysispacks/nosql.go` `NoSQLQuestions`) | `judge/injection.go`, `policy.go` | the general bundle (`judge/bundle.go:135`) |
| Missing authorization | `authorization_candidate` | `authorization-components-v9`; `authorization-response-disclosure-v1`; `authorization-participation-v1` (`analysispacks/authorization.go:17-38`) | `subject_control`: request_selected, not_selected, unknown; `guard_adequacy`: none, adequate, inadequate, unknown; `access_adequacy`: adequate, inadequate, unknown (`:75-103`) | `applyAuthorizationPolicy` (`judge/authorization.go:12`) | facets, subject, operation, guards, method_safe, peer_access, security fields, written values, response fields, access (`judge/authorization.go:138` `wireAuthorization`); an instruction that speaks of `isGranted`, `ROLE_USER` and Symfony's user contract (`judge/client.go:300-312`; question text `analysispacks/authorization.go:79`) |
| Mass assignment | `mass_assignment_candidate` | `mass-assignment-components-v1`; `-v2` when a field is an `owner_reference` (`analysispacks/mass_assignment.go:6-14`) | `key_control`: request_chosen, fixed, unknown; `key_restriction`: none, adequate, inadequate, unknown; `field_impact`: privileged_field, no_sensitive_field, unknown (`analysispacks/mass_assignment.go:55-85`) | `applyMassAssignmentPolicy` (`judge/mass_assignment.go:12`) | `wireMassAssignment` (`judge/wire_facts.go:72`); instruction mentions `property_exists` (`judge/client.go`, mass-assignment branch) |

## 3. Parts another language could reuse

| Part | Package | What it gives | Used by today |
| --- | --- | --- | --- |
| SQL statement recognizer and text pieces | `parse` (`parse/sql_text.go:78,108`) | whether an argument is SQL text; holes; class and rule | Python and JavaScript SQL text records; PHP SQL text records |
| Hole placement, removed on 2026-12-28 | `parse` (`parse/sql_text.go:340-400`) | each hole inside or outside quotes | None |
| Deployment readers | `deployconf` (Apache, nginx, Dockerfile, cron, env keys, `php.ini`) | directives, scopes, ownership, schedules | `langphp` only |
| Configured values (environment and config reads) | `parse` (`parse/configured_logging.go`) | acquisition and transfer paths of configured values | Python and PHP logging and outbound |
| Account facts, contracts, questions, policy | `analysis/account.go`, `analysispacks/account.go`, `judge/account.go` | kind, facts, validation, wire form; new contracts need `accountContractOK` | JavaScript and PHP |
| Exposure facts, contracts, policy | `analysis/exposure.go`, `analysispacks/exposure.go`, `judge/exposure.go` | as above; new contracts need the check at `judge/exposure.go:23` | JavaScript and PHP |
| Configuration facts, checks, policy | `analysis/configuration.go`, `analysispacks/configuration.go`, `judge/configuration.go` | checks and CWEs; the effect sentence is per check, not per framework | JavaScript and PHP |
| Document-operation request | `judge/document_operation.go`, `analysispacks/nosql.go` | one request and two questions for a database package call | JavaScript |
| Authorization and mass-assignment facts, census roles | `analysis/authorization.go`, `analysis/mass_assignment.go` | guards, access, security fields | JavaScript and PHP |
| Family registration | `analysispacks/families.go` | adding `lang.Python` to `Languages` adds a component root ID (`:63-71`); whether that changes request bytes is not verified | all |

## 4. Notes for the design

Short, from the draft I made before the change of plan. Opinions, not facts.

- Weak password hashing, exposure and configuration can reach Python with no new question. Each needs a new contract
  ID only on new records, so existing request bytes stay as they are.
- Three separate SQL column readers exist: JavaScript `compareColumn` (`langjs/account.go:283`), PHP regexes
  (`langphp/account_plain.go:124-240`) and Python `storageWrite` regexes (`langpy/sql.go:112-147`). None uses
  `parse.SQLStatementText`. One shared reader of "which column a hole or positional placeholder is compared with or
  written to" would serve password hashing, enumeration, authorization and mass assignment in all three languages.
- The configuration effect sentence for `csrf_disabled` and `debug_enabled` names Symfony and PHP. A Python record
  would need its own text. Taking the text from a contract on the record when one is present would leave PHP bytes
  unchanged.
- The MongoDB contract names the npm driver. PyMongo and the PHP library need their own driver sentence and entry notes
  (PHP `$_GET` brackets build arrays). The document-operation questions themselves are language neutral.
- Python has no entry access and no data-model reader. Enumeration, authorization and mass assignment in Python depend
  on both.
- Authorization: the failed record-reach question closed half of the reachable records. A design where a model answer
  can raise a record to Confirmed but can close it only with a guard the scanner recorded would not mark anything
  Protected wrongly. Owner evidence could come from data models the scanner reads (Sequelize, Mongoose, Prisma,
  Doctrine; Django and SQLAlchemy to add), from `REFERENCES` in SQL schema files, or from another operation on the same
  table that the code already scopes by the caller.
- A fuller draft plan (order, file estimates, outlines) is in `.zazz/ephemeral/parity-specs/00-overview.md`; it was read
  at the feature branch, not at `stage`, and its line numbers for `analysispacks/nosql.go` are wrong (the contract text is
  at line 31).
