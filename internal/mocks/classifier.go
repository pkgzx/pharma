package mocks

import (
	"context"
	"regexp"
	"strings"

	"github.com/pkgzx/pharma/internal/domain"
)

const (
	SeriousWords = "(?i)(hospital|muerte|fallec|riesgo)"
)

var (
	seriousPattern = regexp.MustCompile(SeriousWords)
)

type KeywordClassifier struct {
}

func (kc KeywordClassifier) Classify(ctx context.Context, c domain.Case) (domain.Severity, error) {
	reaction := c.Reaction

	if strings.TrimSpace(reaction) == "" {
		return domain.Unknown, nil
	}

	isSerious := seriousPattern.Match([]byte(reaction))

	if isSerious {
		return domain.Serious, nil
	}
	return domain.NonSerious, nil
}
