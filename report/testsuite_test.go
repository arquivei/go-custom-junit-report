package report

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewTestSuite(t *testing.T) {
	actual := NewTestSuite("id", "name")

	expected := &TestSuite{
		ID:       "id",
		Name:     "name",
		Tests:    0,
		Failures: 0,
		Errors:   0,
	}

	assert.Equal(t, expected, actual)
}

func TestNewAnonymousTestSuite(t *testing.T) {
	actual := NewAnonymousTestSuite()

	expected := &TestSuite{
		Tests:    0,
		Failures: 0,
		Errors:   0,
	}

	assert.Equal(t, expected, actual)
}

func TestAddTestCase_Success(t *testing.T) {
	actual := NewAnonymousTestSuite()
	err := actual.AddTestCase(NewAnonymousTestCase())
	assert.Nil(t, err)

	err = actual.AddTestCase(NewAnonymousTestCase())
	assert.Nil(t, err)

	err = actual.AddTestCase(NewAnonymousTestCase())
	assert.Nil(t, err)

	assert.Equal(t, 3, len(actual.TestCases))
}

func TestAddTestCase_Error(t *testing.T) {
	actual := NewAnonymousTestSuite()
	err := actual.AddTestCase(NewTestCase("1", "name", "class"))
	assert.Nil(t, err)

	err = actual.AddTestCase(NewTestCase("1", "name", "class"))
	assert.NotNil(t, err)

	err = actual.AddTestCase(NewTestCase("2", "name", "class"))
	assert.Nil(t, err)

	assert.Equal(t, 2, len(actual.TestCases))
}

func TestRemoveTestCase(t *testing.T) {
	actual := NewAnonymousTestSuite()
	err := actual.AddTestCase(NewTestCase("1", "name", "class"))
	assert.Nil(t, err)

	err = actual.AddTestCase(NewTestCase("2", "name", "class"))
	assert.Nil(t, err)

	actual.RemoveTestCase("1")

	assert.Equal(t, 1, len(actual.TestCases))
}

func TestRemoveTestCase_EmptyIDDoesNothing(t *testing.T) {
	actual := NewAnonymousTestSuite()
	assert.NoError(t, actual.AddTestCase(NewAnonymousTestCase()))

	actual.RemoveTestCase("")

	assert.Len(t, actual.TestCases, 1)
}

func TestAddProperty(t *testing.T) {
	actual := NewAnonymousTestSuite()
	actual.AddProperty("env", "staging")

	assert.Equal(t, []Property{{Name: "env", Value: "staging"}}, actual.Properties)
}

func TestSuiteStartEnd(t *testing.T) {
	actual := NewAnonymousTestSuite()
	actual.End()
	assert.Zero(t, actual.Time, "End without Start does nothing")

	actual.Start()
	actual.End()
	assert.False(t, actual.Timestamp.IsZero())
	assert.Less(t, actual.Time, time.Minute)
}
