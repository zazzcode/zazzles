id: zazzles.logging.java
version: 1
languages: java

# Java sensitive-data logging guidelines

## Logging

Check the final logger field, its factory, the receiver at the call and the single string argument. Match the annotated HTTP key to the parameter of this handler. For a helper, follow the argument and parameter at the recorded call site. A different invocation of that helper can log a different field.

An authorization or cookie header carries credentials by protocol. Treat a field name as a hint. Check whether the message contains the value itself, a redacted value or only a fact such as its length.

## Do not claim

A logger name alone cannot establish what gets written. Require evidence that any redaction applies before this call. Leave the destination, formatter, enabled levels, access and retention unresolved without supporting evidence.
