# go-custom-junit-report

Create custom JUnit XML reports in Go.

## What is this package?

go-custom-junit-report writes test results as a JUnit XML report, the format
that CI/CD tools such as GitLab, Bitbucket and Jenkins read. Most test
frameworks write this report on their own. This package is for tests that run
outside of one, such as integration or smoke tests driven by your own code.

```sh
go get github.com/arquivei/go-custom-junit-report
```

Requires Go 1.22 or later.

## How to use it

```go
package main

import (
	"log"

	"github.com/arquivei/go-custom-junit-report/report"
)

func main() {
	suites := report.NewTestSuites("", "integration")

	suite := report.NewTestSuite("api", "API checks")
	suite.AddProperty("env", "staging")
	suite.Start() // sets the suite timestamp and starts timing it
	if err := suites.AddTestSuite(suite); err != nil {
		log.Fatal(err)
	}

	testCase := report.NewTestCase("", "login", "api")
	testCase.Start() // starts timing the test

	output, err := checkLogin() // your test code

	testCase.End() // stops timing the test
	testCase.SetSystemOut(output)
	testCase.AddFailureFrom(err) // does nothing when err is nil

	if err := suite.AddTestCase(testCase); err != nil {
		log.Fatal(err)
	}

	skipped := report.NewTestCase("", "metrics", "api")
	skipped.Skip("metrics endpoint disabled on staging")
	if err := suite.AddTestCase(skipped); err != nil {
		log.Fatal(err)
	}

	suite.End()

	if err := suites.SaveReport("report.xml"); err != nil {
		log.Fatal(err)
	}
}
```

The test counts and the durations of the suites are calculated when the report
is written. Besides `SaveReport`, the report can be written with
`suites.WriteTo(w)` to any `io.Writer`, or returned as bytes by
`suites.MakeReport()`.

Use a failure when a check did not pass (`AddFailure`, `AddFailureFrom`) and an
error when the test could not run to completion, such as a panic or an
unreachable dependency (`AddError`, `AddErrorFrom`).

The methods of `TestSuites`, `TestSuite` and `TestCase` are safe for concurrent
use, so test cases can run in parallel goroutines. Reading or writing the
struct fields directly is not.

## Generated XML

**Example:**

```xml
<?xml version="1.0" encoding="UTF-8"?>
<testsuites name="integration" tests="3" failures="1" errors="0" skipped="1" time="2.000">
    <testsuite id="api" name="API checks" tests="3" failures="1" errors="0" skipped="1" time="2.000" timestamp="2026-01-02T03:04:05" hostname="ci-runner">
        <properties>
            <property name="env" value="staging"></property>
        </properties>
        <testcase name="health" classname="api" time="1.000"></testcase>
        <testcase name="login" classname="api" file="checks/login.go" line="42" time="1.000">
            <failure message="expected status 200, got 401" type="*errors.errorString">expected status 200, got 401</failure>
            <system-out>POST /login</system-out>
        </testcase>
        <testcase name="metrics" classname="api">
            <skipped message="metrics endpoint disabled on staging"></skipped>
        </testcase>
    </testsuite>
</testsuites>
```

Times are in seconds. Each test case is counted once: as an error if it has an
error, otherwise as a failure if it has a failure, otherwise as skipped if it
was skipped. Attributes marked "omitted when empty" are left out of the XML
when their value is empty or zero.

### testsuites

The root element. It contains the `testsuite` elements.

| Attribute | Description                         | Observations                                     |
| --------- | ----------------------------------- | ------------------------------------------------ |
| id        | ID of the report                    | Omitted when empty                               |
| name      | Name of the report                  | Omitted when empty                               |
| tests     | Number of test cases                | Calculated                                       |
| failures  | Number of failed test cases         | Calculated                                       |
| errors    | Number of test cases with an error  | Calculated                                       |
| skipped   | Number of skipped test cases        | Calculated                                       |
| time      | Duration of the run, in seconds     | Sum of the suites, unless set. Omitted when zero |

### testsuite

Groups test cases. It contains an optional `properties` element, the
`testcase` elements, and optional `system-out` and `system-err` elements.

| Attribute | Description                         | Observations                                          |
| --------- | ----------------------------------- | ----------------------------------------------------- |
| id        | ID of the suite, unique in the report | Omitted when empty                                  |
| name      | Name of the suite                   | Omitted when empty                                    |
| tests     | Number of test cases                | Calculated                                            |
| failures  | Number of failed test cases         | Calculated                                            |
| errors    | Number of test cases with an error  | Calculated                                            |
| skipped   | Number of skipped test cases        | Calculated                                            |
| time      | Duration of the suite, in seconds   | Sum of the test cases, unless set. Omitted when zero  |
| timestamp | Time the suite started (ISO 8601)   | Set by `Start`. Omitted when empty                    |
| hostname  | Host the suite ran on               | Omitted when empty                                    |

`properties` holds one `property` element, with `name` and `value` attributes,
for each call to `AddProperty`.

### testcase

A single test. It contains optional `skipped`, `error`, `failure`,
`system-out` and `system-err` elements.

| Attribute | Description                         | Observations                     |
| --------- | ----------------------------------- | -------------------------------- |
| id        | ID of the test case, unique in the suite | Omitted when empty          |
| name      | Name of the test case               | Omitted when empty               |
| classname | Name of the module being tested     | Omitted when empty               |
| file      | File of the test                    | Omitted when empty               |
| line      | Line of the test                    | Omitted when zero                |
| time      | Duration of the test, in seconds    | Set by `End`. Omitted when zero  |

### failure and error

A test case has at most one `failure` and one `error` element. Several
failures (or errors) added to the same test case are merged into one: the
messages are joined with `; `, the type is the first one set, and the contents
are joined with a blank line.

| Attribute | Description                  | Observations       |
| --------- | ---------------------------- | ------------------ |
| message   | Short description            | Omitted when empty |
| type      | Kind of failure or error     | Omitted when empty |

The element's text holds the details, such as a stack trace.
`NewFailureFrom(err)` and `NewErrorFrom(err)` fill the message with
`err.Error()`, the type with the Go type of the innermost wrapped error, and the
text with `fmt.Sprintf("%+v", err)`.

### skipped

Marks a test case that was not run.

| Attribute | Description        | Observations       |
| --------- | ------------------ | ------------------ |
| message   | Reason of the skip | Omitted when empty |

## Development

```sh
go test -race ./...
go test ./report -update   # rewrites the expected report in report/testdata
```

See [CHANGELOG.md](CHANGELOG.md) for the changes between versions.
