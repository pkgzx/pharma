package domain

type State string

const (
	Received State = "received"
	Validated State = "validated"
	Classified State = "classified"
	InRevision State = "in_revision"
	Aproved State = "aproved"
	Rejected State = "rejected"
	Sent State = "sent"
	Confirmed State = "confirmed"
	Scaled State = "scaled"
	Failed State = "failed"
)