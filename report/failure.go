package report

import (
	"errors"
	"fmt"
)

// Failure corresponds to a failure tag inside testcase. Add one when a test
// assertion does not hold.
//
// Message maps to the optional message attribute, Type maps to the optional
// type attribute, and Content maps to the tag's text, which can hold a detailed
// description of the failure, such as the expected and actual values or the
// file and line.
//
// A test case can receive several failures through TestCase.AddFailure. The
// JUnit format allows a single failure element per test case, so they are
// merged into one element when the report is written.
type Failure struct {
	Message string
	Type    string
	Content string
}

// NewFailure returns a Failure with the given message, type, and content.
func NewFailure(msg string, failureType string, content string) *Failure {
	return &Failure{
		Message: msg,
		Type:    failureType,
		Content: content,
	}
}

// NewAnonymousFailure returns a Failure with the given content, but no message
// and type.
func NewAnonymousFailure(content string) *Failure {
	return &Failure{
		Content: content,
	}
}

// NewFailureFrom returns a Failure built from err: Message is err.Error(), Type
// is the Go type of the innermost wrapped error, and Content is the "%+v"
// formatting of err, which includes the stack trace for errors that carry one.
// It returns nil when err is nil.
func NewFailureFrom(err error) *Failure {
	if err == nil {
		return nil
	}

	return &Failure{
		Message: err.Error(),
		Type:    errorType(err),
		Content: fmt.Sprintf("%+v", err),
	}
}

// errorType returns the Go type name of the innermost error in err's chain.
// Joined errors (several wrapped errors) stop the walk, since they have no
// single innermost error.
func errorType(err error) string {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return fmt.Sprintf("%T", err)
		}
		err = next
	}
}
