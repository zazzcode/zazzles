package analysispacks

import "testing"

// TestJavaInstanceMethodNames pins each original receiver and operation independently.
func TestJavaInstanceMethodNames(t *testing.T) {
	outbound, ok := JavaOutboundMethods.Get("headForHeaders")
	if !ok || outbound.Receiver != "org.springframework.web.client.RestOperations" || outbound.Operation != "RestOperations.headForHeaders" {
		t.Errorf("outbound row %+v, present %v", outbound, ok)
	}
	decoder, ok := JavaDeserializationMethods.Get("fromXML")
	if !ok || decoder.Receiver != "com.thoughtworks.xstream.XStream" || decoder.Operation != "XStream.fromXML" {
		t.Errorf("decoder row %+v, present %v", decoder, ok)
	}
	redirect, ok := JavaRedirectMethods.Get("sendRedirect")
	if !ok || redirect.SimpleReceiver != "HttpServletResponse" || redirect.Operation != "HttpServletResponse.sendRedirect" {
		t.Errorf("redirect row %+v, present %v", redirect, ok)
	}
	if JavaServletResponse != "jakarta.servlet.http.HttpServletResponse" {
		t.Errorf("qualified response name %q", JavaServletResponse)
	}
	for _, name := range []string{"", "HeadForHeaders", "fromXml", "SendRedirect", "Redirect"} {
		if row, ok := JavaOutboundMethods.Get(name); ok || row != (JavaOutboundMethod{}) {
			t.Errorf("%q got outbound row %+v, present %v", name, row, ok)
		}
		if row, ok := JavaDeserializationMethods.Get(name); ok || row != (JavaDeserializationMethod{}) {
			t.Errorf("%q got decoder row %+v, present %v", name, row, ok)
		}
		if row, ok := JavaRedirectMethods.Get(name); ok || row != (JavaRedirectMethod{}) {
			t.Errorf("%q got redirect row %+v, present %v", name, row, ok)
		}
	}
}

// TestJavaInstanceLookupAllocatesNothing checks one hit and one miss per table.
func TestJavaInstanceLookupAllocatesNothing(t *testing.T) {
	correct := true
	allocations := testing.AllocsPerRun(1000, func() {
		_, client := JavaOutboundMethods.Get(JavaHeadForHeaders)
		_, decoder := JavaDeserializationMethods.Get(JavaFromXML)
		_, redirect := JavaRedirectMethods.Get(JavaSendRedirect)
		_, a := JavaOutboundMethods.Get("absent")
		_, b := JavaDeserializationMethods.Get("absent")
		_, c := JavaRedirectMethods.Get("absent")
		correct = correct && client && decoder && redirect && !a && !b && !c
	})
	if allocations != 0 || !correct {
		t.Errorf("got %v allocations and correct=%v, want zero allocations and all lookups correct", allocations, correct)
	}
}
