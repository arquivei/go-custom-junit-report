package report

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"
	"time"
)

// TestSuites maps to the testsuites tag, the root of the report. Its fields
// are:
//
//   - ID: optional ID, written to the id attribute.
//   - Name: optional name, written to the name attribute.
//   - Time: optional duration of the whole run, written to the time attribute
//     in seconds. When it is left at zero, the report uses the sum of the suite
//     times.
//   - Tests, Failures, Errors, Skipped: totals over all suites. They are
//     calculated when the report is written.
//   - TestSuites: test suites, each written to its own testsuite tag.
//
// The methods of TestSuites are safe for concurrent use, and can run while
// other goroutines add test cases and failures through the methods of
// TestSuite and TestCase. Reading or writing the fields directly is not safe.
type TestSuites struct {
	ID         string
	Name       string
	Tests      int
	Failures   int
	Errors     int
	Skipped    int
	Time       time.Duration
	TestSuites []*TestSuite

	mu sync.Mutex
	// resolvedTime plays the same role as in TestSuite.
	resolvedTime time.Duration
}

// NewTestSuites creates a new TestSuites with the given id and name.
func NewTestSuites(id string, name string) *TestSuites {
	return &TestSuites{
		ID:   id,
		Name: name,
	}
}

// NewAnonymousTestSuites returns an empty TestSuites.
func NewAnonymousTestSuites() *TestSuites {
	return &TestSuites{}
}

// AddTestSuite adds a TestSuite. If the test suite has an ID, it must be unique
// within the suites, otherwise an error is returned.
func (suites *TestSuites) AddTestSuite(suite *TestSuite) error {
	suites.mu.Lock()
	defer suites.mu.Unlock()

	if len(suite.ID) > 0 {
		for _, s := range suites.TestSuites {
			if s.ID == suite.ID {
				return fmt.Errorf(
					"cannot add test suite: suites ID=%s already contains a suite with ID=%s",
					suites.ID,
					suite.ID,
				)
			}
		}
	}

	suites.TestSuites = append(suites.TestSuites, suite)
	return nil
}

// RemoveTestSuite removes the suite with the given id, if there is one. It does
// nothing when id is empty.
func (suites *TestSuites) RemoveTestSuite(id string) {
	if id == "" {
		return
	}

	suites.mu.Lock()
	defer suites.mu.Unlock()

	suites.TestSuites = slices.DeleteFunc(suites.TestSuites, func(s *TestSuite) bool {
		return s.ID == id
	})
}

// WriteTo writes the report XML to w and returns the number of bytes written.
// It calculates the totals (tests, failures, errors, skipped and time) first.
// It implements io.WriterTo.
func (suites *TestSuites) WriteTo(w io.Writer) (int64, error) {
	cw := &countingWriter{w: w}

	if _, err := io.WriteString(cw, xml.Header); err != nil {
		return cw.n, err
	}

	enc := xml.NewEncoder(cw)
	enc.Indent("", "    ")
	if err := enc.Encode(suites); err != nil {
		return cw.n, err
	}

	_, err := io.WriteString(cw, "\n")
	return cw.n, err
}

// MarshalXML implements xml.Marshaler, so that a TestSuites can also be passed
// to xml.Marshal. It calculates the totals first.
func (suites *TestSuites) MarshalXML(enc *xml.Encoder, start xml.StartElement) error {
	return enc.Encode(suites.resolve())
}

// MakeReport returns the report XML. Use it when the report goes somewhere
// other than a file or an io.Writer.
func (suites *TestSuites) MakeReport() ([]byte, error) {
	var buf bytes.Buffer
	if _, err := suites.WriteTo(&buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// SaveReport writes the report XML to the named file, creating it with
// permission 0644 or truncating it if it exists.
func (suites *TestSuites) SaveReport(filename string) (err error) {
	f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()

	_, err = suites.WriteTo(f)
	return err
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (cw *countingWriter) Write(p []byte) (int, error) {
	n, err := cw.w.Write(p)
	cw.n += int64(n)
	return n, err
}
