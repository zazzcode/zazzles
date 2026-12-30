package analysispacks

import "testing"

// TestJavaRequestLookupAllocatesNothing checks the zero row as well as a read.
func TestJavaRequestLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		read, hit := JavaRequestMethods.Get("getParameter")
		missing, known := JavaRequestMethods.Get("GetParameter")
		if !hit || !read.Read || read.Returns != JavaRequestObject || known || missing.Read || missing.Returns != JavaRequestObject {
			t.Fatal("unexpected servlet request membership or return kind")
		}
	})
	if n != 0 {
		t.Errorf("request method lookups allocated %v times, want zero", n)
	}
}
