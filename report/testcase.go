package report

import (
	"sync"
	"time"
)

// TestCase maps to a testcase tag, which represents a single test. Its fields
// are:
//
//   - ID: optional ID, written to the id attribute. If set, it must be unique
//     within the test suite.
//   - Name: optional name, written to the name attribute.
//   - Classname: optional name of the module being tested, written to the
//     classname attribute.
//   - File and Line: optional location of the test, written to the file and
//     line attributes. GitLab uses them to link a failure to the source.
//   - Time: optional duration of the test, written to the time attribute in
//     seconds. Start and End fill it in.
//   - Failures: failures of the test. They are merged into one failure tag.
//   - Errors: errors of the test. They are merged into one error tag.
//   - Skipped: set when the test was not run. Written to the skipped tag.
//   - SystemOut and SystemErr: optional output of the test, written to the
//     system-out and system-err tags.
//   - Content: deprecated, use SystemOut. Written to the system-out tag,
//     before SystemOut.
//
// The methods of TestCase are safe for concurrent use. Reading or writing the
// fields directly is not.
type TestCase struct {
	ID        string
	Name      string
	Classname string
	File      string
	Line      int
	Time      time.Duration
	Failures  []*Failure
	Errors    []*Error
	Skipped   *Skipped
	SystemOut string
	SystemErr string

	// Deprecated: use SystemOut. Content is written to the system-out tag.
	Content string

	mu        sync.Mutex
	startTime time.Time
}

// NewTestCase returns a test case with the given id, name, and classname.
func NewTestCase(id string, name string, classname string) *TestCase {
	return &TestCase{
		ID:        id,
		Name:      name,
		Classname: classname,
	}
}

// NewAnonymousTestCase returns an empty test case.
func NewAnonymousTestCase() *TestCase {
	return &TestCase{}
}

// SetContent sets the test case content.
//
// Deprecated: use SetSystemOut. The content is written to the system-out tag.
func (testCase *TestCase) SetContent(c string) {
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	testCase.Content = c
}

// SetSystemOut sets the standard output of the test.
func (testCase *TestCase) SetSystemOut(out string) {
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	testCase.SystemOut = out
}

// SetSystemErr sets the standard error output of the test.
func (testCase *TestCase) SetSystemErr(out string) {
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	testCase.SystemErr = out
}

// SetLocation sets the file and line of the test.
func (testCase *TestCase) SetLocation(file string, line int) {
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	testCase.File = file
	testCase.Line = line
}

// AddFailure adds a failure to the test case. A nil failure is ignored.
func (testCase *TestCase) AddFailure(f *Failure) {
	if f == nil {
		return
	}
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	testCase.Failures = append(testCase.Failures, f)
}

// AddFailureFrom adds a failure built from err with NewFailureFrom. It does
// nothing when err is nil, so it can be called with the result of a check
// without testing it first.
func (testCase *TestCase) AddFailureFrom(err error) {
	testCase.AddFailure(NewFailureFrom(err))
}

// AddError adds an error to the test case. A nil error is ignored.
func (testCase *TestCase) AddError(e *Error) {
	if e == nil {
		return
	}
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	testCase.Errors = append(testCase.Errors, e)
}

// AddErrorFrom adds an error built from err with NewErrorFrom. It does nothing
// when err is nil.
func (testCase *TestCase) AddErrorFrom(err error) {
	testCase.AddError(NewErrorFrom(err))
}

// Skip marks the test case as skipped, with msg as the reason.
func (testCase *TestCase) Skip(msg string) {
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	testCase.Skipped = NewSkipped(msg)
}

// Start records the time the test started.
func (testCase *TestCase) Start() {
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	testCase.startTime = time.Now()
}

// End sets Time to the time elapsed since Start. It does nothing if Start was
// not called.
func (testCase *TestCase) End() {
	testCase.mu.Lock()
	defer testCase.mu.Unlock()
	if testCase.startTime.IsZero() {
		return
	}
	testCase.Time = time.Since(testCase.startTime)
}

// status is the outcome of a test case. Each test case has exactly one, so
// that tests = passed + failures + errors + skipped.
type status int

const (
	statusPassed status = iota
	statusSkipped
	statusFailed
	statusErrored
)

// status returns the outcome of the test case. An error takes precedence over
// a failure, and a failure over a skip. The caller must hold testCase.mu.
func (testCase *TestCase) status() status {
	switch {
	case len(testCase.Errors) > 0:
		return statusErrored
	case len(testCase.Failures) > 0:
		return statusFailed
	case testCase.Skipped != nil:
		return statusSkipped
	default:
		return statusPassed
	}
}
