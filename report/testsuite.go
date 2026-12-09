package report

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

// TestSuite maps to a testsuite tag, which groups test cases. Its fields are:
//
//   - ID: optional ID, written to the id attribute. If set, it must be unique
//     within the test suites.
//   - Name: optional name, written to the name attribute.
//   - Timestamp: optional time the suite started, written to the timestamp
//     attribute. Start fills it in.
//   - Hostname: optional host the suite ran on, written to the hostname
//     attribute.
//   - Time: optional duration of the suite, written to the time attribute in
//     seconds. When it is left at zero, the report uses the sum of the test
//     case times. Set it, or call Start and End, to include setup and teardown
//     time.
//   - Tests, Failures, Errors, Skipped: number of test cases, of failed test
//     cases, of test cases with an error, and of skipped test cases. They are
//     calculated when the report is written.
//   - Properties: optional properties of the suite, such as the environment
//     or the commit, written to the properties tag.
//   - TestCases: test cases of the suite, each written to its own testcase tag.
//   - SystemOut and SystemErr: optional output of the suite, written to the
//     system-out and system-err tags.
//
// The methods of TestSuite are safe for concurrent use. Reading or writing the
// fields directly is not.
type TestSuite struct {
	ID         string
	Name       string
	Timestamp  time.Time
	Hostname   string
	Time       time.Duration
	Tests      int
	Failures   int
	Errors     int
	Skipped    int
	Properties []Property
	TestCases  []*TestCase
	SystemOut  string
	SystemErr  string

	mu        sync.Mutex
	startTime time.Time
	// resolvedTime is the value Time received from the last calculation. When
	// Time still holds it, the user has not set Time and it is calculated
	// again.
	resolvedTime time.Duration
}

// Property is a name and value pair, written to a property tag.
type Property struct {
	Name  string
	Value string
}

// NewTestSuite returns a new TestSuite with the given id and name.
func NewTestSuite(id string, name string) *TestSuite {
	return &TestSuite{
		ID:   id,
		Name: name,
	}
}

// NewAnonymousTestSuite returns a new empty TestSuite.
func NewAnonymousTestSuite() *TestSuite {
	return &TestSuite{}
}

// AddTestCase adds a TestCase to the suite. If the test case has an ID, it must
// be unique within the suite, otherwise an error is returned.
func (suite *TestSuite) AddTestCase(testcase *TestCase) error {
	suite.mu.Lock()
	defer suite.mu.Unlock()

	if len(testcase.ID) > 0 {
		for _, c := range suite.TestCases {
			if c.ID == testcase.ID {
				return fmt.Errorf(
					"cannot add test case: suite ID=%s already contains a case with ID=%s",
					suite.ID,
					testcase.ID,
				)
			}
		}
	}

	suite.TestCases = append(suite.TestCases, testcase)
	return nil
}

// RemoveTestCase removes the test case with the given id from the suite, if
// there is one. It does nothing when id is empty.
func (suite *TestSuite) RemoveTestCase(id string) {
	if id == "" {
		return
	}

	suite.mu.Lock()
	defer suite.mu.Unlock()

	suite.TestCases = slices.DeleteFunc(suite.TestCases, func(c *TestCase) bool {
		return c.ID == id
	})
}

// AddProperty adds a property to the suite.
func (suite *TestSuite) AddProperty(name string, value string) {
	suite.mu.Lock()
	defer suite.mu.Unlock()
	suite.Properties = append(suite.Properties, Property{Name: name, Value: value})
}

// Start sets Timestamp to the current time and records it as the start of the
// suite.
func (suite *TestSuite) Start() {
	suite.mu.Lock()
	defer suite.mu.Unlock()
	suite.startTime = time.Now()
	suite.Timestamp = suite.startTime
}

// End sets Time to the time elapsed since Start. It does nothing if Start was
// not called.
func (suite *TestSuite) End() {
	suite.mu.Lock()
	defer suite.mu.Unlock()
	if suite.startTime.IsZero() {
		return
	}
	suite.Time = time.Since(suite.startTime)
}
