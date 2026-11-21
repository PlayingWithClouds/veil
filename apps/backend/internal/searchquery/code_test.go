package searchquery

import "testing"

func TestFindCode(t *testing.T) {
	cases := []struct {
		text  string
		code  string
		found bool
	}{
		{"MISM-240", "MISM-240", true},
		{"mism240", "MISM-240", true},
		{"mism-240 tsubasa", "MISM-240", true},
		{"MISM240 anal", "MISM-240", true},
		{"ssis-01", "SSIS-001", true},
		{"FC2-PPV-1234567", "FC2-PPV-1234567", true},
		{"fc2 ppv 1234567", "FC2-PPV-1234567", true},
		{"HEYZO 1234", "HEYZO-1234", true},
		{"012345-678", "012345-678", true},
		{"porn2024 anal", "", false},
		{"top 10", "", false},
		{"riley reid", "", false},
	}
	for _, testCase := range cases {
		code, found := FindCode(testCase.text)
		if found != testCase.found || (found && code.String() != testCase.code) {
			t.Errorf("FindCode(%q) = %q, %v; want %q, %v", testCase.text, code.String(), found, testCase.code, testCase.found)
		}
	}
}

func TestCodeIn(t *testing.T) {
	code, _ := FindCode("MISM-240")
	cases := map[string]bool{
		"MISM-240 Throat training":     true,
		"[mism240] throat":             true,
		"mism00240":                    true,
		"MISM 240 uncensored leak":     true,
		"MISM-2401 something":          false,
		"XMISM-240":                    false,
		"MISM-241":                     false,
		"Japanese teen throat trained": false,
	}
	for title, want := range cases {
		if got := code.In(title); got != want {
			t.Errorf("In(%q) = %v, want %v", title, got, want)
		}
	}
	fc2, _ := FindCode("FC2-PPV-1234567")
	if !fc2.In("FC2PPV 1234567 amateur") || fc2.In("FC2-PPV-12345678") {
		t.Error("FC2 code matched wrongly")
	}
}
