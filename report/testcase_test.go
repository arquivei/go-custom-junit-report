package report

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewTestCase(t *testing.T) {
	actual := NewTestCase("id", "name", "classname")

	expected := &TestCase{
		ID:        "id",
		Name:      "name",
		Classname: "classname",
	}

	assert.Equal(t, expected, actual)
}

func TestNewAnonymousTestCase(t *testing.T) {
	actual := NewAnonymousTestCase()

	expected := &TestCase{}

	assert.Equal(t, expected, actual)
}

func TestSetContent(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.SetContent("content")

	expected := &TestCase{
		Content: "content",
	}

	assert.Equal(t, expected, actual)
}

func TestAddFailure_One(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.AddFailure(NewAnonymousFailure("content"))

	expected := &TestCase{
		Failures: []*Failure{
			{
				Content: "content",
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestAddFailure_Many(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.AddFailure(NewAnonymousFailure("content1"))
	actual.AddFailure(NewAnonymousFailure("content2"))
	actual.AddFailure(NewFailure("msg", "type", "content3"))

	expected := &TestCase{
		Failures: []*Failure{
			{
				Content: "content1",
			},
			{
				Content: "content2",
			},
			{
				Message: "msg",
				Type:    "type",
				Content: "content3",
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestAddError_One(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.AddError(NewAnonymousError("content"))

	expected := &TestCase{
		Errors: []*Error{
			{
				Content: "content",
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestAddError_Many(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.AddError(NewAnonymousError("content1"))
	actual.AddError(NewAnonymousError("content2"))
	actual.AddError(NewError("message", "type", "content3"))

	expected := &TestCase{
		Errors: []*Error{
			{
				Content: "content1",
			},
			{
				Content: "content2",
			},
			{
				Message: "message",
				Type:    "type",
				Content: "content3",
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestStart(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.Start()

	assert.NotNil(t, actual.startTime)
}

func TestEnd(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.Start()
	actual.End()

	assert.NotNil(t, actual.Time)
}

func TestEnd_WithoutStartDoesNothing(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.End()

	assert.Zero(t, actual.Time)
}

func TestEnd_MeasuresDuration(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.Start()
	time.Sleep(time.Millisecond)
	actual.End()

	assert.GreaterOrEqual(t, actual.Time, time.Millisecond)
	assert.Less(t, actual.Time, time.Minute)
}

func TestSkip(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.Skip("reason")

	assert.Equal(t, &Skipped{Message: "reason"}, actual.Skipped)
}

func TestSetters(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.SetSystemOut("out")
	actual.SetSystemErr("err")
	actual.SetLocation("file.go", 7)

	assert.Equal(t, "out", actual.SystemOut)
	assert.Equal(t, "err", actual.SystemErr)
	assert.Equal(t, "file.go", actual.File)
	assert.Equal(t, 7, actual.Line)
}

func TestAddFailureFrom(t *testing.T) {
	actual := NewAnonymousTestCase()
	actual.AddFailureFrom(nil)
	actual.AddErrorFrom(nil)
	actual.AddFailure(nil)
	actual.AddError(nil)
	assert.Empty(t, actual.Failures)
	assert.Empty(t, actual.Errors)

	actual.AddFailureFrom(errors.New("f"))
	actual.AddErrorFrom(errors.New("e"))
	assert.Len(t, actual.Failures, 1)
	assert.Len(t, actual.Errors, 1)
}
