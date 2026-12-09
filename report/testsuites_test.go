package report

import (
	"bytes"
	"encoding/xml"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// update rewrites the golden files in testdata: go test ./report -update
var update = flag.Bool("update", false, "rewrite golden files in testdata")

func TestNewTestSuites(t *testing.T) {
	actual := NewTestSuites("id", "name")

	assert.Equal(t, &TestSuites{ID: "id", Name: "name"}, actual)
}

func TestNewAnonymousTestSuites(t *testing.T) {
	assert.Equal(t, &TestSuites{}, NewAnonymousTestSuites())
}

func TestAddTestSuite_Success(t *testing.T) {
	actual := NewAnonymousTestSuites()
	require.NoError(t, actual.AddTestSuite(NewAnonymousTestSuite()))
	require.NoError(t, actual.AddTestSuite(NewAnonymousTestSuite()))
	require.NoError(t, actual.AddTestSuite(NewTestSuite("id", "name")))

	assert.Len(t, actual.TestSuites, 3)
}

func TestAddTestSuite_Error(t *testing.T) {
	actual := NewAnonymousTestSuites()
	require.NoError(t, actual.AddTestSuite(NewAnonymousTestSuite()))
	require.NoError(t, actual.AddTestSuite(NewTestSuite("id", "name")))
	assert.Error(t, actual.AddTestSuite(NewTestSuite("id", "name")))

	assert.Len(t, actual.TestSuites, 2)
}

func TestRemoveTestSuite(t *testing.T) {
	actual := NewAnonymousTestSuites()
	require.NoError(t, actual.AddTestSuite(NewTestSuite("id1", "name")))
	require.NoError(t, actual.AddTestSuite(NewTestSuite("id2", "name")))

	actual.RemoveTestSuite("id1")

	require.Len(t, actual.TestSuites, 1)
	assert.Equal(t, "id2", actual.TestSuites[0].ID)
}

func TestRemoveTestSuite_EmptyIDDoesNothing(t *testing.T) {
	actual := NewAnonymousTestSuites()
	require.NoError(t, actual.AddTestSuite(NewAnonymousTestSuite()))

	actual.RemoveTestSuite("")

	assert.Len(t, actual.TestSuites, 1)
}

func TestMakeReport(t *testing.T) {
	suites := NewTestSuites("testsuites#1", "test_report")

	suite1 := NewTestSuite("testsuite#1", "suite 1")
	suite1.Timestamp = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	suite1.Hostname = "ci-runner"
	suite1.AddProperty("env", "staging")

	case1 := NewTestCase("case#1", "case 1", "report.TestMakeReport")
	case1.Time = 1500 * time.Millisecond
	case1.SetSystemOut("all good")
	require.NoError(t, suite1.AddTestCase(case1))

	case2 := NewTestCase("case#2", "case 2", "report.TestMakeReport")
	case2.Time = 250 * time.Millisecond
	case2.SetLocation("report/testsuites_test.go", 42)
	case2.AddFailure(NewFailure("msg1", "type_fail", "test failure 1"))
	case2.AddFailure(NewFailure("msg2", "type_fail", "test failure 2"))
	require.NoError(t, suite1.AddTestCase(case2))

	case3 := NewTestCase("case#3", "case 3", "report.TestMakeReport")
	case3.AddError(NewError("msg3", "type_err", "test error 1"))
	case3.SetSystemErr("stack <trace> & more")
	require.NoError(t, suite1.AddTestCase(case3))

	case4 := NewTestCase("case#4", "case 4", "report.TestMakeReport")
	case4.Skip("not on this platform")
	require.NoError(t, suite1.AddTestCase(case4))

	require.NoError(t, suites.AddTestSuite(suite1))

	suite2 := NewAnonymousTestSuite()
	require.NoError(t, suite2.AddTestCase(NewAnonymousTestCase()))
	require.NoError(t, suite2.AddTestCase(NewAnonymousTestCase()))
	require.NoError(t, suites.AddTestSuite(suite2))

	actual, err := suites.MakeReport()
	require.NoError(t, err)

	golden := filepath.Join("testdata", "make_report_expected.xml")
	if *update {
		require.NoError(t, os.WriteFile(golden, actual, 0o644))
	}
	assert.Equal(t, string(mustLoadFile("make_report_expected.xml")), string(actual))
}

func TestMakeReport_TimeInSeconds(t *testing.T) {
	suites := NewAnonymousTestSuites()
	suite := NewAnonymousTestSuite()
	tc := NewAnonymousTestCase()
	tc.Time = 1500 * time.Millisecond
	require.NoError(t, suite.AddTestCase(tc))
	require.NoError(t, suites.AddTestSuite(suite))

	report := mustParse(t, suites)

	assert.Equal(t, "1.500", report.Time)
	assert.Equal(t, "1.500", report.Suites[0].Time)
	assert.Equal(t, "1.500", report.Suites[0].Cases[0].Time)
}

func TestResolve_CountsEachTestCaseOnce(t *testing.T) {
	failure := &Failure{Content: "c"}
	errorItem := &Error{Content: "c"}

	suites := &TestSuites{
		TestSuites: []*TestSuite{
			{
				TestCases: []*TestCase{
					// error and failure: counted as an error only
					{Time: 2, Failures: []*Failure{failure}, Errors: []*Error{errorItem}},
					// several failures: counted once
					{Time: 12, Failures: []*Failure{failure, failure}},
					{Time: 22, Errors: []*Error{errorItem}},
					// skipped and failed: counted as a failure only
					{Time: 1, Skipped: &Skipped{}, Failures: []*Failure{failure}},
					{Time: 3, Skipped: &Skipped{}},
					{Time: 30},
				},
			},
			{
				TestCases: []*TestCase{{Time: 31}},
			},
		},
	}

	for range 2 { // resolving twice gives the same result
		suites.resolve()

		s1 := suites.TestSuites[0]
		assert.Equal(t, []int{6, 2, 2, 1}, []int{s1.Tests, s1.Failures, s1.Errors, s1.Skipped})
		assert.Equal(t, time.Duration(70), s1.Time)

		s2 := suites.TestSuites[1]
		assert.Equal(t, []int{1, 0, 0, 0}, []int{s2.Tests, s2.Failures, s2.Errors, s2.Skipped})
		assert.Equal(t, time.Duration(31), s2.Time)

		assert.Equal(t, []int{7, 2, 2, 1}, []int{suites.Tests, suites.Failures, suites.Errors, suites.Skipped})
		assert.Equal(t, time.Duration(101), suites.Time)
	}
}

func TestResolve_RecalculatesAfterNewTestCases(t *testing.T) {
	suites := NewAnonymousTestSuites()
	suite := NewAnonymousTestSuite()
	require.NoError(t, suites.AddTestSuite(suite))
	require.NoError(t, suite.AddTestCase(&TestCase{Time: time.Second}))

	suites.resolve()
	assert.Equal(t, time.Second, suite.Time)

	require.NoError(t, suite.AddTestCase(&TestCase{Time: time.Second}))
	suites.resolve()
	assert.Equal(t, 2*time.Second, suite.Time)
	assert.Equal(t, 2*time.Second, suites.Time)
}

func TestResolve_KeepsTimeSetByUser(t *testing.T) {
	suites := NewAnonymousTestSuites()
	suite := NewAnonymousTestSuite()
	require.NoError(t, suites.AddTestSuite(suite))
	require.NoError(t, suite.AddTestCase(&TestCase{Time: time.Second}))

	suites.resolve()
	suite.Time = 5 * time.Second // includes setup and teardown
	suites.Time = 7 * time.Second

	suites.resolve()
	assert.Equal(t, 5*time.Second, suite.Time)
	assert.Equal(t, 7*time.Second, suites.Time)
}

func TestMakeReport_MergesFailuresIntoOneTag(t *testing.T) {
	suites := NewAnonymousTestSuites()
	suite := NewAnonymousTestSuite()
	tc := NewAnonymousTestCase()
	tc.AddFailure(NewFailure("first", "", "content 1"))
	tc.AddFailure(NewFailure("second", "assert", "content 2"))
	tc.AddError(NewAnonymousError("boom"))
	require.NoError(t, suite.AddTestCase(tc))
	require.NoError(t, suites.AddTestSuite(suite))

	c := mustParse(t, suites).Suites[0].Cases[0]

	require.Len(t, c.Failures, 1)
	assert.Equal(t, "first; second", c.Failures[0].Message)
	assert.Equal(t, "assert", c.Failures[0].Type)
	assert.Equal(t, "content 1\n\ncontent 2", c.Failures[0].Content)
	require.Len(t, c.Errors, 1)
	assert.Equal(t, "boom", c.Errors[0].Content)
}

func TestMakeReport_ContentGoesToSystemOut(t *testing.T) {
	suites := NewAnonymousTestSuites()
	suite := NewAnonymousTestSuite()
	tc := NewAnonymousTestCase()
	tc.SetContent("legacy")
	tc.SetSystemOut("new")
	tc.AddFailureFrom(errors.New("x"))
	require.NoError(t, suite.AddTestCase(tc))
	require.NoError(t, suites.AddTestSuite(suite))

	c := mustParse(t, suites).Suites[0].Cases[0]

	assert.Equal(t, "legacy\nnew", c.SystemOut)
	assert.Empty(t, strings.TrimSpace(c.Text), "no text directly inside testcase")
}

func TestWriteTo(t *testing.T) {
	suites := NewTestSuites("id", "name")
	var buf bytes.Buffer

	n, err := suites.WriteTo(&buf)

	require.NoError(t, err)
	assert.Equal(t, int64(buf.Len()), n)
	assert.Equal(t,
		xml.Header+`<testsuites id="id" name="name" tests="0" failures="0" errors="0" skipped="0"></testsuites>`+"\n",
		buf.String())
}

func TestXMLMarshal(t *testing.T) {
	suites := NewTestSuites("id", "name")

	fromMarshal, err := xml.Marshal(suites)
	require.NoError(t, err)

	assert.Equal(t,
		`<testsuites id="id" name="name" tests="0" failures="0" errors="0" skipped="0"></testsuites>`,
		string(fromMarshal))
}

func TestSaveReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.xml")
	require.NoError(t, os.WriteFile(path, bytes.Repeat([]byte("x"), 4096), 0o644))
	suites := NewTestSuites("id", "name")

	require.NoError(t, suites.SaveReport(path))

	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	expected, err := suites.MakeReport()
	require.NoError(t, err)
	assert.Equal(t, string(expected), string(saved), "old content is truncated")
}

func TestSaveReport_Error(t *testing.T) {
	err := NewAnonymousTestSuites().SaveReport(filepath.Join(t.TempDir(), "missing", "report.xml"))

	assert.Error(t, err)
}

// TestConcurrentUse runs with -race in CI: building a report while test cases
// are added from other goroutines must not race.
func TestConcurrentUse(t *testing.T) {
	suites := NewAnonymousTestSuites()
	suite := NewAnonymousTestSuite()
	require.NoError(t, suites.AddTestSuite(suite))

	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tc := NewAnonymousTestCase()
			assert.NoError(t, suite.AddTestCase(tc))
			tc.Start()
			tc.AddFailureFrom(errors.New("failed"))
			tc.SetSystemOut("out")
			tc.End()
			_, err := suites.MakeReport()
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	report := mustParse(t, suites)
	assert.Equal(t, 20, report.Tests)
	assert.Equal(t, 20, report.Failures)
}

// parsedReport reads a report back with the element names of the JUnit schema,
// so that tests check what a CI tool would read.
type parsedReport struct {
	XMLName  xml.Name `xml:"testsuites"`
	Tests    int      `xml:"tests,attr"`
	Failures int      `xml:"failures,attr"`
	Time     string   `xml:"time,attr"`
	Suites   []struct {
		Time  string `xml:"time,attr"`
		Cases []struct {
			Time     string `xml:"time,attr"`
			Text     string `xml:",chardata"`
			Failures []struct {
				Message string `xml:"message,attr"`
				Type    string `xml:"type,attr"`
				Content string `xml:",chardata"`
			} `xml:"failure"`
			Errors []struct {
				Content string `xml:",chardata"`
			} `xml:"error"`
			SystemOut string `xml:"system-out"`
		} `xml:"testcase"`
	} `xml:"testsuite"`
}

func mustParse(t *testing.T, suites *TestSuites) parsedReport {
	t.Helper()

	content, err := suites.MakeReport()
	require.NoError(t, err)

	var report parsedReport
	require.NoError(t, xml.Unmarshal(content, &report))

	return report
}

func mustLoadFile(name string) []byte {
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		panic(err)
	}

	return b
}
