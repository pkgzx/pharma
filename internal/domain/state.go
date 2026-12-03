package domain

type State string

const (
	Received State = "received"
	Validated State = "validated"
	Classified State = "classified"
	InReview State = "in_review"
	Approved State = "approved"
	Rejected State = "rejected"
	Sent State = "sent"
	Confirmed State = "confirmed"
	Scalated State = "scalated"
	Failed State = "failed"
)