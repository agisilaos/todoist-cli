package assignees

import (
	"strings"

	apprefs "github.com/agisilaos/todoist-cli/internal/app/refs"
)

type Collaborator struct {
	ID    string
	Name  string
	Email string
}

type ParsedRef struct {
	ID   string
	IsMe bool
}

func ParseRef(ref string) ParsedRef {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return ParsedRef{}
	}
	if strings.EqualFold(trimmed, "me") {
		return ParsedRef{IsMe: true}
	}
	normalized, direct := apprefs.NormalizeRef(trimmed)
	if direct {
		return ParsedRef{ID: normalized}
	}
	return ParsedRef{}
}

func MatchCollaboratorID(ref string, collaborators []Collaborator) (id string, candidates []apprefs.Candidate, found bool) {
	trimmed := strings.TrimSpace(ref)
	var matches collaboratorMatches
	// A later ID or email still takes precedence over any display names.
	for i := range collaborators {
		c := &collaborators[i]
		if c.ID == trimmed || strings.EqualFold(c.Email, trimmed) {
			return c.ID, nil, true
		}
		if strings.EqualFold(c.Name, trimmed) {
			matches.add(c)
		}
	}
	if matches.first == nil {
		lower := strings.ToLower(trimmed)
		for i := range collaborators {
			c := &collaborators[i]
			if strings.Contains(strings.ToLower(c.Name), lower) || strings.Contains(strings.ToLower(c.Email), lower) {
				matches.add(c)
			}
		}
	}
	if matches.first != nil && matches.candidates == nil {
		return matches.first.ID, nil, true
	}
	return "", matches.candidates, false
}

// A unique match needs only an ID. Format display labels on ambiguity.
type collaboratorMatches struct {
	first      *Collaborator
	candidates []apprefs.Candidate
}

func (m *collaboratorMatches) add(c *Collaborator) {
	if m.first == nil {
		m.first = c
		return
	}
	if m.candidates == nil {
		m.candidates = []apprefs.Candidate{candidate(m.first), candidate(c)}
		return
	}
	m.candidates = append(m.candidates, candidate(c))
}

func candidate(c *Collaborator) apprefs.Candidate {
	return apprefs.Candidate{ID: c.ID, Name: c.Name + " <" + c.Email + ">"}
}
