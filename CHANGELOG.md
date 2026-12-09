# Changelog

## Unreleased

This release changes the generated XML to follow the JUnit format. Reports
written by earlier versions were read wrongly by CI tools, so the new output is
different on purpose. Release it as a new minor version (v0.x) or a new major
version.

### Fixed

- The `time` attributes are written in seconds (`time="1.500"`). They used to
  be written in nanoseconds, which CI tools read as seconds.
- The `failures` and `errors` attributes count test cases, as JUnit defines
  them, instead of failure and error elements. Each test case is counted once:
  an error takes precedence over a failure, and a failure over a skip.
- Several failures (or errors) added to one test case are merged into a single
  `<failure>` (or `<error>`) element, since the JUnit format allows only one.
- Test case output is written to `<system-out>` instead of as text mixed with
  the child elements of `<testcase>`.
- `TestCase.End` without `TestCase.Start` no longer sets a duration of about
  2000 years.
- A suite or root `Time` set by the user is no longer overwritten by the sum of
  its test cases.
- `RemoveTestCase("")` and `RemoveTestSuite("")` no longer remove the first
  item without an ID.
- `SaveReport` returns the error from closing the file.

### Added

- Skipped tests: `TestCase.Skip`, the `Skipped` type, and `skipped` counts on
  `<testsuite>` and `<testsuites>`.
- `<system-out>` and `<system-err>`: `TestCase.SetSystemOut`,
  `TestCase.SetSystemErr`, and `SystemOut`/`SystemErr` on `TestSuite`.
- Suite attributes `timestamp` and `hostname`, suite `<properties>`
  (`TestSuite.AddProperty`), and `TestSuite.Start`/`TestSuite.End`.
- `file` and `line` on `<testcase>` (`TestCase.SetLocation`).
- `NewFailureFrom`, `NewErrorFrom`, `TestCase.AddFailureFrom` and
  `TestCase.AddErrorFrom`, which build a failure or error from a Go `error`
  and do nothing when it is nil.
- `TestSuites.WriteTo` (`io.WriterTo`), and `TestSuites` can be passed to
  `xml.Marshal`.
- The methods of `TestSuites`, `TestSuite` and `TestCase` are safe for
  concurrent use.
- CI on GitHub Actions: gofmt, go vet, tests with the race detector, and
  golangci-lint.

### Changed

- Requires Go 1.22.
- `TestCase.Content` and `TestCase.SetContent` are deprecated; use `SystemOut`
  and `SetSystemOut`.
- `Error` is now defined as `type Error Failure`. It keeps the same fields.
- The public structs no longer carry `xml` struct tags, and `TestSuites` no
  longer has an `XMLName` field. The XML is built from internal types.
- The report ends with a newline.
