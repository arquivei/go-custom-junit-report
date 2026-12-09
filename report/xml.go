package report

import (
	"encoding/xml"
	"strconv"
	"strings"
	"time"
)

// This file holds the XML representation of the report. The public types keep
// the values in Go form (time.Duration, several failures per test case) and are
// converted here into what the JUnit format expects (seconds, one failure tag).

// timestampLayout is the ISO 8601 layout, without time zone, that the JUnit
// schema uses for the timestamp attribute.
const timestampLayout = "2006-01-02T15:04:05"

type xmlTestSuites struct {
	XMLName  xml.Name       `xml:"testsuites"`
	ID       string         `xml:"id,attr,omitempty"`
	Name     string         `xml:"name,attr,omitempty"`
	Tests    int            `xml:"tests,attr"`
	Failures int            `xml:"failures,attr"`
	Errors   int            `xml:"errors,attr"`
	Skipped  int            `xml:"skipped,attr"`
	Time     string         `xml:"time,attr,omitempty"`
	Suites   []xmlTestSuite `xml:"testsuite"`
}

type xmlTestSuite struct {
	ID         string         `xml:"id,attr,omitempty"`
	Name       string         `xml:"name,attr,omitempty"`
	Tests      int            `xml:"tests,attr"`
	Failures   int            `xml:"failures,attr"`
	Errors     int            `xml:"errors,attr"`
	Skipped    int            `xml:"skipped,attr"`
	Time       string         `xml:"time,attr,omitempty"`
	Timestamp  string         `xml:"timestamp,attr,omitempty"`
	Hostname   string         `xml:"hostname,attr,omitempty"`
	Properties *xmlProperties `xml:"properties"`
	Cases      []xmlTestCase  `xml:"testcase"`
	SystemOut  string         `xml:"system-out,omitempty"`
	SystemErr  string         `xml:"system-err,omitempty"`
}

type xmlProperties struct {
	Properties []xmlProperty `xml:"property"`
}

type xmlProperty struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type xmlTestCase struct {
	ID        string      `xml:"id,attr,omitempty"`
	Name      string      `xml:"name,attr,omitempty"`
	Classname string      `xml:"classname,attr,omitempty"`
	File      string      `xml:"file,attr,omitempty"`
	Line      int         `xml:"line,attr,omitempty"`
	Time      string      `xml:"time,attr,omitempty"`
	Skipped   *xmlSkipped `xml:"skipped"`
	Error     *xmlResult  `xml:"error"`
	Failure   *xmlResult  `xml:"failure"`
	SystemOut string      `xml:"system-out,omitempty"`
	SystemErr string      `xml:"system-err,omitempty"`
}

type xmlResult struct {
	Message string `xml:"message,attr,omitempty"`
	Type    string `xml:"type,attr,omitempty"`
	Content string `xml:",chardata"`
}

type xmlSkipped struct {
	Message string `xml:"message,attr,omitempty"`
	Content string `xml:",chardata"`
}

// resolve calculates the totals of every suite and of the root, stores them in
// the public fields, and returns the XML representation. Calling it several
// times gives the same result. It locks the root, then each suite, then each
// test case, always in that order.
func (suites *TestSuites) resolve() xmlTestSuites {
	suites.mu.Lock()
	defer suites.mu.Unlock()

	out := xmlTestSuites{
		ID:     suites.ID,
		Name:   suites.Name,
		Suites: make([]xmlTestSuite, 0, len(suites.TestSuites)),
	}

	var tests, failures, errs, skipped int
	var total time.Duration
	for _, suite := range suites.TestSuites {
		xs := suite.resolve()
		out.Suites = append(out.Suites, xs)

		tests += xs.Tests
		failures += xs.Failures
		errs += xs.Errors
		skipped += xs.Skipped
		total += suite.Time
	}

	suites.Tests, suites.Failures, suites.Errors, suites.Skipped = tests, failures, errs, skipped
	suites.Time = resolveTime(suites.Time, &suites.resolvedTime, total)

	out.Tests, out.Failures, out.Errors, out.Skipped = tests, failures, errs, skipped
	out.Time = formatSeconds(suites.Time)

	return out
}

// resolve does for one suite what TestSuites.resolve does for the root. After
// it returns, suite.Time holds the suite's final duration.
func (suite *TestSuite) resolve() xmlTestSuite {
	suite.mu.Lock()
	defer suite.mu.Unlock()

	out := xmlTestSuite{
		ID:        suite.ID,
		Name:      suite.Name,
		Hostname:  suite.Hostname,
		SystemOut: suite.SystemOut,
		SystemErr: suite.SystemErr,
		Cases:     make([]xmlTestCase, 0, len(suite.TestCases)),
	}
	if !suite.Timestamp.IsZero() {
		out.Timestamp = suite.Timestamp.Format(timestampLayout)
	}
	if len(suite.Properties) > 0 {
		out.Properties = &xmlProperties{}
		for _, p := range suite.Properties {
			out.Properties.Properties = append(out.Properties.Properties, xmlProperty(p))
		}
	}

	var total time.Duration
	for _, testCase := range suite.TestCases {
		xc, st, d := testCase.resolve()
		out.Cases = append(out.Cases, xc)

		out.Tests++
		switch st {
		case statusErrored:
			out.Errors++
		case statusFailed:
			out.Failures++
		case statusSkipped:
			out.Skipped++
		}
		total += d
	}

	suite.Tests, suite.Failures, suite.Errors, suite.Skipped = out.Tests, out.Failures, out.Errors, out.Skipped
	suite.Time = resolveTime(suite.Time, &suite.resolvedTime, total)
	out.Time = formatSeconds(suite.Time)

	return out
}

// resolve returns the XML representation of the test case, its status and its
// duration.
func (testCase *TestCase) resolve() (xmlTestCase, status, time.Duration) {
	testCase.mu.Lock()
	defer testCase.mu.Unlock()

	out := xmlTestCase{
		ID:        testCase.ID,
		Name:      testCase.Name,
		Classname: testCase.Classname,
		File:      testCase.File,
		Line:      testCase.Line,
		Time:      formatSeconds(testCase.Time),
		SystemOut: joinNonEmpty("\n", testCase.Content, testCase.SystemOut),
		SystemErr: testCase.SystemErr,
		Failure:   mergeFailures(testCase.Failures),
	}
	if testCase.Skipped != nil {
		out.Skipped = &xmlSkipped{
			Message: testCase.Skipped.Message,
			Content: testCase.Skipped.Content,
		}
	}

	errs := make([]*Failure, 0, len(testCase.Errors))
	for _, e := range testCase.Errors {
		errs = append(errs, (*Failure)(e))
	}
	out.Error = mergeFailures(errs)

	return out, testCase.status(), testCase.Time
}

// resolveTime returns the duration to report: the one the user set, or the
// calculated one when the user left it at zero or it still holds the previous
// calculation.
func resolveTime(current time.Duration, resolved *time.Duration, calculated time.Duration) time.Duration {
	if current != 0 && current != *resolved {
		return current
	}
	*resolved = calculated
	return calculated
}

// mergeFailures turns several failures into the single tag the JUnit format
// allows: the messages are joined with "; ", the type is the first one set,
// and the contents are joined with a blank line.
func mergeFailures(failures []*Failure) *xmlResult {
	if len(failures) == 0 {
		return nil
	}

	var messages, contents []string
	var failureType string
	for _, f := range failures {
		messages = append(messages, f.Message)
		contents = append(contents, f.Content)
		if failureType == "" {
			failureType = f.Type
		}
	}

	return &xmlResult{
		Message: joinNonEmpty("; ", messages...),
		Type:    failureType,
		Content: joinNonEmpty("\n\n", contents...),
	}
}

func joinNonEmpty(sep string, parts ...string) string {
	kept := parts[:0:0]
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, sep)
}

// formatSeconds writes d in seconds with millisecond precision, as JUnit
// expects. It returns an empty string for zero, so the attribute is omitted.
func formatSeconds(d time.Duration) string {
	if d == 0 {
		return ""
	}
	return strconv.FormatFloat(d.Seconds(), 'f', 3, 64)
}
