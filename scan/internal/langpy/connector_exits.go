package langpy

// pythonExitCalls lists the qualified calls the guard reader treats as exits.
// A bare HTTPException constructor falls through in Python.
var pythonExitCalls = map[string]bool{"flask.abort": true, "werkzeug.exceptions.abort": true, "sys.exit": true, "fastapi.HTTPException": true}
