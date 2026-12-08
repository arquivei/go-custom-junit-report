package report

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewFailure(t *testing.T) {
	actual := NewFailure("message", "type", "content")

	expected := &Failure{
		Message: "message",
		Type:    "type",
		Content: "content",
	}

	assert.Equal(t, expected, actual)
}

func TestNewAnonymousFailure(t *testing.T) {
	actual := NewAnonymousFailure("content")

	expected := &Failure{
		Content: "content",
	}

	assert.Equal(t, expected, actual)
}

type customErr struct{}

func (customErr) Error() string { return "custom" }

func TestNewFailureFrom(t *testing.T) {
	assert.Nil(t, NewFailureFrom(nil))

	actual := NewFailureFrom(fmt.Errorf("wrapped: %w", customErr{}))

	assert.Equal(t, &Failure{
		Message: "wrapped: custom",
		Type:    "report.customErr",
		Content: "wrapped: custom",
	}, actual)
}

func TestNewFailureFrom_JoinedErrors(t *testing.T) {
	actual := NewFailureFrom(errors.Join(errors.New("a"), customErr{}))

	assert.Equal(t, "*errors.joinError", actual.Type)
}
