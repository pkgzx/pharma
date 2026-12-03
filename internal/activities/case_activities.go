package activities

import (
	"context"

	"github.com/pkgzx/pharma/internal/domain"
)

type CaseActivities struct {
	Classifier Classifier
}

func (ca *CaseActivities) ClassifyCase(ctx context.Context, c domain.Case) (domain.Severity, error){
	return ca.Classifier.Classify(ctx, c)
}