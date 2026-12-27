# Python coding guidelines

Use this standard when a change adds or edits Python code. Add the project's
own rules as further sections. The formatter and the linter are named in the
[project preferences](project-preferences.md).

## Imports

**Why.** Imports at the top show at once what a file depends on, and a missing
package stops the application at the start, not during a request. With a
conditional import, the code that runs depends on the machine. Nobody can tell
from the file which function protects the data.

1. Put all imports at the top of the file, conditional ones too. Never put one
   in the middle or at the end.
2. Import each name from one place. Use a conditional import only for a
   technical need, and name the need in a comment: two supported versions, an
   optional package, an operating system, or `TYPE_CHECKING`.
3. Import inside a function only when the import must wait: the framework
   requires it, as in Django's `ready()`, two modules import each other, or the
   module is measurably slow to load.
4. Never fall back to a weaker function for security, such as escaping,
   validation, access checks or encryption. Let the application fail to start.
5. In a repair, leave imports that you do not need to change. When a conditional
   import supplies the protection, check and test every side of it.

Desired:

```python
from markupsafe import escape
```

Not desired, because a missing package silently turns escaping off:

```python
try:
    from markupsafe import escape
except ImportError:
    def escape(value):
        return value
```
