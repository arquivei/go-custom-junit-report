package report

// Skipped corresponds to a skipped tag inside testcase and marks a test case
// that was not run. Message maps to the optional message attribute, which can
// hold the reason, and Content maps to the tag's text.
type Skipped struct {
	Message string
	Content string
}

// NewSkipped returns a Skipped with the given message.
func NewSkipped(msg string) *Skipped {
	return &Skipped{Message: msg}
}
