package domain

import (
	"time"

)

type Case struct {
	ID string
	Patient Patient
	Source string
	Drug string
	Reaction string
	DateReceived time.Time
	Severity Severity
	State string
}

type Patient struct {
	Name string
	Age int
	Gender string
}