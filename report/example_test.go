package report_test

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/arquivei/go-custom-junit-report/report"
)

func checkHealth() error { return nil }

func checkLogin() error { return errors.New("expected status 200, got 401") }

func Example() {
	suites := report.NewTestSuites("", "integration")

	suite := report.NewTestSuite("api", "API checks")
	suite.AddProperty("env", "staging")
	if err := suites.AddTestSuite(suite); err != nil {
		fmt.Println(err)
		return
	}

	checks := []struct {
		name string
		run  func() error
	}{
		{"health", checkHealth},
		{"login", checkLogin},
	}

	for _, check := range checks {
		testCase := report.NewTestCase("", check.name, "api")
		testCase.Start()
		testCase.AddFailureFrom(check.run()) // does nothing when the check passes
		testCase.End()
		testCase.Time = time.Second // fixed here only so the output below is stable

		if err := suite.AddTestCase(testCase); err != nil {
			fmt.Println(err)
			return
		}
	}

	skipped := report.NewTestCase("", "metrics", "api")
	skipped.Skip("metrics endpoint disabled on staging")
	if err := suite.AddTestCase(skipped); err != nil {
		fmt.Println(err)
		return
	}

	// Use suites.SaveReport("report.xml") to write to a file instead.
	if _, err := suites.WriteTo(os.Stdout); err != nil {
		fmt.Println(err)
	}

	// Output:
	// <?xml version="1.0" encoding="UTF-8"?>
	// <testsuites name="integration" tests="3" failures="1" errors="0" skipped="1" time="2.000">
	//     <testsuite id="api" name="API checks" tests="3" failures="1" errors="0" skipped="1" time="2.000">
	//         <properties>
	//             <property name="env" value="staging"></property>
	//         </properties>
	//         <testcase name="health" classname="api" time="1.000"></testcase>
	//         <testcase name="login" classname="api" time="1.000">
	//             <failure message="expected status 200, got 401" type="*errors.errorString">expected status 200, got 401</failure>
	//         </testcase>
	//         <testcase name="metrics" classname="api">
	//             <skipped message="metrics endpoint disabled on staging"></skipped>
	//         </testcase>
	//     </testsuite>
	// </testsuites>
}
