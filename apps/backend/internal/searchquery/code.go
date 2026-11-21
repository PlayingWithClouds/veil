// Package searchquery reads what a search text means beyond its words: a JAV
// release code ("MISM-240", "FC2-PPV-1234567", "HEYZO-1234", "012345-678")
// names exactly one video, so only results carrying that code answer it.
package searchquery

import (
	"regexp"
	"strings"
)

// Code is a JAV release code: the label a studio gives a series and the
// number within it, as the studio writes them.
type Code struct {
	Label  string
	Number string
	// pattern finds the code in a title, however the title spells it.
	pattern *regexp.Regexp
}

// String is the code as studios print it: "MISM-240".
func (code Code) String() string {
	return code.Label + "-" + code.Number
}

// In reports whether text carries the code: any case, with or without the
// dash, with the number zero padded as DMM writes it ("mism00240"), but not
// as part of a longer label or number ("XMISM-240", "MISM-2401").
func (code Code) In(text string) bool {
	return code.pattern.MatchString(text)
}

var (
	// fc2Code is an FC2 content market code: "FC2-PPV-1234567", "fc2 ppv 1234567", "FC2-1234567".
	fc2Code = regexp.MustCompile(`(?i)^fc2[\s_-]*(?:ppv[\s_-]*)?(\d{5,8})$`)
	// heyzoCode is a HEYZO release: "HEYZO-1234", "heyzo 1234".
	heyzoCode = regexp.MustCompile(`(?i)^heyzo[\s_-]*(\d{3,4})$`)
	// dateCode is a Caribbeancom or 1Pondo style release: "012345-678", "012345_678".
	dateCode = regexp.MustCompile(`^(\d{6})[-_](\d{2,3})$`)
	// labelCode is a label and a number: "MISM-240", "mism240", "SSIS-001".
	labelCode = regexp.MustCompile(`(?i)^([a-z]{2,6})(-?)(\d{2,5})$`)
	// uppercaseLabel is a label typed in capitals, which says it's a code even without a dash.
	uppercaseLabel = regexp.MustCompile(`^[A-Z]{2,6}\d`)
)

// FindCode returns the JAV code a search text names, if any. FC2 and HEYZO
// codes may be split by spaces; a label code must be one word, and inside a
// longer search it needs a dash or a label in capitals ("porn2024 anal" is no
// code, "MISM240 anal" and "mism-240 anal" are).
func FindCode(text string) (Code, bool) {
	trimmed := strings.TrimSpace(text)
	if code, found := specialCode(trimmed); found {
		return code, true
	}
	words := strings.Fields(trimmed)
	for _, word := range words {
		if code, found := specialCode(word); found {
			return code, true
		}
		match := labelCode.FindStringSubmatch(word)
		if match == nil {
			continue
		}
		dashed := match[2] != ""
		if len(words) > 1 && !dashed && !uppercaseLabel.MatchString(word) {
			continue
		}
		return labelled(strings.ToUpper(match[1]), match[3]), true
	}
	return Code{}, false
}

// specialCode reads text as a whole FC2, HEYZO or date code.
func specialCode(text string) (Code, bool) {
	if match := fc2Code.FindStringSubmatch(text); match != nil {
		return Code{Label: "FC2-PPV", Number: match[1], pattern: fc2Pattern(match[1])}, true
	}
	if match := heyzoCode.FindStringSubmatch(text); match != nil {
		return labelled("HEYZO", match[1]), true
	}
	if match := dateCode.FindStringSubmatch(text); match != nil {
		return Code{Label: match[1], Number: match[2], pattern: datePattern(match[1], match[2])}, true
	}
	return Code{}, false
}

// labelled is a label code, its number padded to three digits ("SSIS-1" is
// printed "SSIS-001").
func labelled(label, number string) Code {
	significant := strings.TrimLeft(number, "0")
	if significant == "" {
		significant = "0"
	}
	printed := significant
	for len(printed) < 3 {
		printed = "0" + printed
	}
	pattern := regexp.MustCompile(`(?i)(?:^|[^a-z])` + label + `[\s_-]*0*` + significant + `(?:[^0-9]|$)`)
	return Code{Label: label, Number: printed, pattern: pattern}
}

// fc2Pattern finds an FC2 code by its number, with or without "PPV".
func fc2Pattern(number string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)fc2[\s_-]*(?:ppv[\s_-]*)?` + number + `(?:[^0-9]|$)`)
}

// datePattern finds a date code with either separator.
func datePattern(date, number string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^0-9])` + date + `[-_ ]` + number + `(?:[^0-9]|$)`)
}
