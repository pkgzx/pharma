package activities

import (
	"context"

	"github.com/pkgzx/pharma/internal/domain"
)

type Classifier interface{
	Classify(ctx context.Context, c domain.Case) (domain.Severity, error)
}