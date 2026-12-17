package sensitivefields

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
)

// listOf builds a list from one credentials entry.
func listOf(t *testing.T, entries ...string) *List {
	t.Helper()
	parsed, err := parse([]byte("version: 1\ncredentials: [\"" + strings.Join(entries, `", "`) + "\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	return newList(parsed)
}

func TestMatchRules(t *testing.T) {
	for _, tc := range []struct{ entry, finds, not string }{
		{"ss_number", "ss_number SS_NUMBER ssNumber ss-number ssnumber SSNumber ss.number _ss_number_", "ss_numbers my_ss_number ss_num number"},
		{"SsNumber", "ss_number SS_NUMBER", "ss_numbers"},
		{"address", "address ADDRESS Address", "ip_address addresses address2 address_line"},
		{"*token", "API_TOKEN resetToken apitoken token TOKEN csrf-token", "tokens token_id tokenizer"},
		{"*TOKEN", "API_TOKEN resetToken apitoken token", "tokens"},
		{"token*", "token tokens token_id tokenizer TokenValue", "api_token"},
		{"*token*", "token api_token tokens my_tokenizer to_ken", "tok_n"},
		{"*_pin", "user_pin userPin pin user-pin PIN userPIN", "shoppin pin_code pins"},
		{"*-pin", "user_pin pin", "shoppin"},
		{"pin_*", "pin pin_code pinCode PINCode", "pinned user_pin"},
		{"*_pin*", "pin user_pin user_pinned userPins", "shoppin shopping"},
		{"*pin_*", "shoppin_code pin", "pinned"},
		{"*_email_*", "email user_email emailAddress userEmailAddress EMAIL", "emails myemail emailing"},
		{"*_ssn_*", "ssn SSNValue userSSN my_ssn_2 customerSSNValue", "ssnvalue classn"},
		{"*_value", "SSNValue ssn2Value $Value", "ssnvalue"},
		{"*_api_key_*", "api_key apiKey apikey myApiKeyValue MY_API_KEY", "myapikey api_keys capi_key"},
	} {
		l := listOf(t, tc.entry)
		for _, name := range strings.Fields(tc.finds) {
			if m, ok := l.Match(name); !ok || m.Entry != tc.entry || m.Group != Credentials {
				t.Errorf("%q does not find %q: %v", tc.entry, name, m)
			}
		}
		for _, name := range append(strings.Fields(tc.not), "", "_", "[]", "\xff") {
			if m, ok := l.Match(name); ok {
				t.Errorf("%q finds %q", m.Entry, name)
			}
		}
	}
	for _, name := range []string{"user email", "email[]", "email[0]", "email:", "email/phone", "email地址", "größe_email", "user.email"} {
		if _, ok := listOf(t, "*_email_*").Match(name); !ok {
			t.Errorf("%q is not found", name)
		}
	}
}

func TestCredentialWins(t *testing.T) {
	entries, err := parse([]byte("version: 1\nidentifiers: ['*_email_*', session]\ncredentials: ['*token', session_key]\ntax_ids: [session_no]\n"))
	if err != nil {
		t.Fatal(err)
	}
	l := newList(entries)
	for name, want := range map[string]Match{
		"email_token": {Credentials, "*token"}, "email": {Identifiers, "*_email_*"}, "SessionKey": {Credentials, "session_key"},
		"session": {Identifiers, "session"}, "SESSION_NO": {TaxIDs, "session_no"},
	} {
		if m, _ := l.Match(name); m != want {
			t.Errorf("%s: got %v, want %v", name, m, want)
		}
	}
}

// The words that the scanner and the installed file of the Agent used before the
// one list. They are the measure for the foundation list, not a part of it.
var (
	earlierCredentials = strings.Fields("password passwd pwd passphrase secret token otp totp mfa credential credentials jwt bearer apikey cvv")
	earlierPairs       = strings.Fields("apikey privatekey sessionid accesskey")
	earlierParts       = strings.Fields("password passwd secret")
	earlierPersonal    = strings.Fields("email phone mobile ssn dob birthdate birthday iban passport")
	earlierCards       = strings.Fields("creditcard cardnumber")
	earlierInstalled   = map[Group][]string{
		Credentials: strings.Fields("password passwd passphrase secret token access_token refresh_token api_key authorization cookie session_id"),
		Identifiers: strings.Fields("username userName email phone date_of_birth address"),
		TaxIDs:      strings.Fields("ssn SSN social_security_number socialSecurityNumber tin itin ein tax_id taxId taxID taxpayer_identification_number vat_number"),
	}
)

// earlierHints returns whether the earlier scanner found a name as a credential
// and as personal data. It reported the first of the two from the left.
func earlierHints(name string) (credential, personal bool) {
	var words []string
	start := true
	runes := []rune(name)
	for i, r := range runes {
		if r == '_' || r == '-' || r == '.' || r == ' ' {
			start = true
			continue
		}
		if start || unicode.IsUpper(r) && i > 0 && (unicode.IsLower(runes[i-1]) || unicode.IsDigit(runes[i-1])) {
			words = append(words, "")
		}
		start = false
		words[len(words)-1] += strings.ToLower(string(r))
	}
	in := func(list []string, s string) bool {
		return strings.Contains(" "+strings.Join(list, " ")+" ", " "+s+" ")
	}
	for i, w := range words {
		pair := ""
		if i+1 < len(words) {
			pair = w + words[i+1]
		}
		credential = credential || in(earlierCredentials, w) || pair != "" && in(earlierPairs, pair)
		personal = personal || in(earlierPersonal, w) || pair != "" && in(earlierCards, pair)
		for _, part := range earlierParts {
			credential = credential || strings.Contains(w, part)
		}
	}
	return credential, personal
}

func TestFoundationFindsWhatWasFoundBefore(t *testing.T) {
	for group, names := range earlierInstalled {
		for _, name := range names {
			if m, ok := Foundation().Match(name); !ok || m.Group != group && (m.Group == Credentials || group == Credentials) {
				t.Errorf("installed name %s: %v", name, m)
			}
		}
	}
	words := strings.Fields("password passwd pwd passphrase secret token otp totp mfa credential credentials jwt bearer apikey cvv " +
		"api key private session id access email phone mobile ssn dob birthdate birthday iban passport credit card number " +
		"user new x my2 sha256 value hash name url mypasswords secretary classn")
	spell := []func(a, b, c string) string{
		func(a, b, c string) string { return a + "_" + b + "_" + c },
		func(a, b, c string) string { return strings.ToUpper(a + "-" + b + "." + c) },
		func(a, b, c string) string { return a + title(b) + title(c) },
		func(a, b, c string) string { return title(a) + strings.ToUpper(b) + title(c) },
		func(a, b, c string) string { return a + b + title(c) },
		func(a, b, c string) string { return a + " " + b + c },
	}
	names, found := 0, 0
	for _, a := range words {
		for _, b := range words {
			for _, c := range append(words, "") {
				for _, f := range spell {
					name := f(a, b, c)
					credential, personal := earlierHints(name)
					names++
					if !credential && !personal {
						continue
					}
					found++
					m, ok := Foundation().Match(name)
					if !ok || credential && m.Group != Credentials {
						t.Fatalf("%s: was found as credential=%t personal=%t, now %v", name, credential, personal, m)
					}
				}
			}
		}
	}
	if names < 500_000 || found < 100_000 {
		t.Fatalf("only %d names, %d of them found before", names, found)
	}
	for _, w := range words {
		if credential, personal := earlierHints(w); personal && !credential {
			if m, _ := Foundation().Match(w); m.Group == Credentials {
				t.Errorf("%s was personal data, now %v", w, m)
			}
		}
	}
}

func title(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func TestFoundationAdditions(t *testing.T) {
	for _, name := range strings.Fields("ss_number SS_NO customerFullName first_name lastName street_address dateOfBirth national_id " +
		"driver_license driversLicense bank_account accountNumber diagnosis card_number cvv iban passport_no API_TOKEN apitoken " +
		"client_secret private_key username address newPassword passcode recoveryCode cvc cvv2 emailaddress phonenumber telephone " +
		"surname familyName given_name driving_licence medical_record_number bank_acct account_no creditcardnumber card_no " +
		"social_security_no national_insurance_number") {
		if _, ok := Foundation().Match(name); !ok {
			t.Errorf("%s is not found", name)
		}
	}
	for _, name := range strings.Fields("name ip_address license_number file_name address_book count status class_no account_note board_notes shipping international_id tokens") {
		if m, ok := Foundation().Match(name); ok {
			t.Errorf("%s is found by %s", name, m.Entry)
		}
	}
}

func BenchmarkMatch(b *testing.B) {
	names := strings.Fields("id userName newPasswordHash created_at customerShippingAddressLine2 title")
	long := strings.Repeat("a_", 5000)
	for _, l := range []struct {
		name string
		list *List
	}{{"foundation", Foundation()}, {"1000 entries", manyEntries()}} {
		b.Run(l.name, func(b *testing.B) {
			for i := range b.N {
				l.list.Match(names[i%len(names)])
			}
		})
		b.Run(l.name+", long name", func(b *testing.B) {
			for range b.N {
				l.list.Match(long)
			}
		})
	}
}

func manyEntries() *List {
	var entries []entry
	for i := range maxEntries {
		p, _ := parseEntry(fmt.Sprintf("*%s%04d*", strings.Repeat("a", 58), i))
		entries = append(entries, entry{"x", Credentials, p})
	}
	return newList(entries)
}
