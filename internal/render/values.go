package render

import (
	"fmt"
	"sort"

	"github.com/Blue-Alien-Tec/clabok/internal/badge"
	"github.com/Blue-Alien-Tec/clabok/internal/model"
	"github.com/Blue-Alien-Tec/clabok/internal/values"
)

func (service *Service) valueResolver() badge.Resolver {
	return badge.Resolver{ProjectDir: service.ProjectDir, Detectors: service.ValueDetectors}
}

func sortedBodyIDs(bodies map[model.ID]string) []model.ID {
	ids := make([]model.ID, 0, len(bodies))
	for id := range bodies {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(left, right int) bool { return ids[left].String() < ids[right].String() })
	return ids
}

// expandValues replaces {{key}} tokens in every body with the configured value detectors. An
// unresolved token fails the render with a stable error code, so sync never writes raw tokens to
// the output.
func (service *Service) expandValues(bodies map[model.ID]string) error {
	resolver := service.valueResolver()
	for _, id := range sortedBodyIDs(bodies) {
		body := bodies[id]
		if !hasValueToken(body) {
			continue
		}
		expanded, problems := values.Expand(body, resolver)
		if len(problems) > 0 {
			problem := problems[0]
			return fail("values.unresolved", "block %s line %d: token %q: %s",
				id, problem.Line, problem.Token, problem.Reason)
		}
		bodies[id] = expanded
	}
	return nil
}

// valueFindings reports every unresolved value token as a blocking acceptance finding.
func (service *Service) valueFindings(bodies map[model.ID]string) []Finding {
	resolver := service.valueResolver()
	findings := make([]Finding, 0)
	for _, id := range sortedBodyIDs(bodies) {
		body := bodies[id]
		if !hasValueToken(body) {
			continue
		}
		for _, problem := range values.Check(body, resolver) {
			findings = append(findings, Finding{
				Code: "values.unresolved",
				Message: fmt.Sprintf("block %s line %d: token %q: %s",
					id, problem.Line, problem.Token, problem.Reason),
				Blocking: true,
			})
		}
	}
	return findings
}

func hasValueToken(body string) bool {
	return len(body) > 2 && containsValueOpen(body)
}

func containsValueOpen(body string) bool {
	for index := 0; index+1 < len(body); index++ {
		if body[index] == '{' && body[index+1] == '{' {
			return true
		}
	}
	return false
}
