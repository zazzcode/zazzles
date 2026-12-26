package langpy

import (
	"slices"
	"strings"
	"testing"
)

// callPathDao has the operation in a function (line 5) and in a method (line 9). load reads
// its own input, so its record has the same dependencies whichever call leads to it.
const callPathDao = "import sqlite3\nfrom flask import request\ndb = sqlite3.connect('items.db')\ndef load():\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('name') + \"'\")\n\n" +
	"class Dao:\n    def read(self, value):\n        return db.execute(\"SELECT * FROM items WHERE name = '\" + str(value) + \"'\")\n" +
	"    def one(self, value):\n        return self.read(value)\n    def two(self, value):\n        return self.read(value)\n" +
	"    def loads(self):\n        return load()\n    def again(self):\n        return load()\n"

// A followed method has a record for each call path too, also when the input is the same and
// when the earlier reading reached the operation through another call.
// The two cases named "same dependencies, function and method" and "... method and function"
// fail without the call path in the comparison of followMethods; the others are controls.
func TestFollowedMethodCallPath(t *testing.T) {
	const (
		route = "from store import Dao, load\n@app.get('/one')\ndef one():\n"
		value = route + "    word = request.args.get('name')\n"
	)
	for _, tt := range []struct {
		name, handlers string
		want           []string
	}{
		{"two inputs", route + "    Dao().read(request.args.get('name'))\n    Dao().read(int(request.args.get('shelf')))\n",
			[]string{"store.py:9 via app.py:8 gets name raw", "store.py:9 via app.py:9 gets shelf int"}},
		{"one input, two calls", value + "    Dao().read(word)\n    Dao().read(word)\n",
			[]string{"store.py:9 via app.py:9 gets name raw", "store.py:9 via app.py:10 gets name raw"}},
		{"one input, two methods", value + "    Dao().one(word)\n    Dao().two(word)\n",
			[]string{"store.py:9 via app.py:9,store.py:11 gets name raw", "store.py:9 via app.py:10,store.py:13 gets name raw"}},
		{"same dependencies, two methods", route + "    Dao().loads()\n    Dao().again()\n",
			[]string{"store.py:5 via app.py:8,store.py:15 gets name raw", "store.py:5 via app.py:9,store.py:17 gets name raw"}},
		{"same dependencies, function and method", route + "    load()\n    Dao().loads()\n",
			[]string{"store.py:5 via app.py:8 gets name raw", "store.py:5 via app.py:9,store.py:15 gets name raw"}},
		{"same dependencies, method and function", route + "    Dao().loads()\n    load()\n",
			[]string{"store.py:5 via app.py:9 gets name raw", "store.py:5 via app.py:8,store.py:15 gets name raw"}},
		{"a loop", value + "    for i in range(3):\n        Dao().read(word)\n",
			[]string{"store.py:9 via app.py:10 gets name raw"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The methods and functions are also read on their own, without a call in app.py.
			got := slices.DeleteFunc(callPathRecords(t, tt.handlers, callPathDao), func(r string) bool { return !strings.Contains(r, " via app.py:") })
			if !slices.Equal(got, tt.want) {
				t.Errorf("records:\n got %q\nwant %q", got, tt.want)
			}
		})
	}
}
