package report

// Error corresponds to an error tag inside testcase. Add one when a test could
// not run to completion because of an unexpected problem, such as a panic or
// an unreachable dependency, as opposed to an assertion that did not hold
// (see Failure).
//
// Error has the same fields as Failure: Message maps to the optional message
// attribute, Type maps to the optional type attribute, and Content maps to the
// tag's text, which can hold details such as a stack trace.
//
// A test case can receive several errors through TestCase.AddError. The JUnit
// format allows a single error element per test case, so they are merged into
// one element when the report is written.
type Error Failure

// NewError returns an Error with the given message, type, and content.
func NewError(msg string, errorType string, content string) *Error {
	return &Error{
		Message: msg,
		Type:    errorType,
		Content: content,
	}
}

// NewAnonymousError returns an Error with the given content, but no message and
// type.
func NewAnonymousError(content string) *Error {
	return &Error{
		Content: content,
	}
}

// NewErrorFrom returns an Error built from err, the same way NewFailureFrom
// builds a Failure. It returns nil when err is nil.
func NewErrorFrom(err error) *Error {
	return (*Error)(NewFailureFrom(err))
}
