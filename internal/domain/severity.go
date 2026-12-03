package domain

type Severity string

const (
	Serious Severity = "serious"
	NonSerious Severity = "non_serious"
	Unknown Severity = "unknown"
)