# Render text in its intended context

Use this standard when a repair changes how a page shows text, or changes a
shared renderer. Record the project's approved components and template
conventions here.

## Rules

- Identify the contract for each output location. Check every caller and
  variant sharing the renderer.
- For plain text use a text renderer or the template engine's contextual
  escaping. Check body text and form values separately. Preserve the
  original text and avoid double encoding.
- Treat a requirement for formatted content as a distinct design decision.
  Confirm allowed formatting before changing the contract.

Desired:

```js
message.textContent = comment.text;
```

Not desired:

```js
message.innerHTML = comment.text;
```

## Prove it

- Test ordinary text, quotes, ampersands, Unicode, empty values and agreed
  size boundaries. Check the rendered result and normal interaction. For an
  interactive page verify hydration, reset and resubmission. Report any
  simulated session, data source or browser dependency.
