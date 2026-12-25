package assignees

import "testing"

func TestParseRef(t *testing.T) {
	got := ParseRef("id:123")
	if got.ID != "123" || got.IsMe {
		t.Fatalf("unexpected parsed ref: %#v", got)
	}
}

func TestMatchCollaboratorID(t *testing.T) {
	id, candidates, found := MatchCollaboratorID("ada@example.com", []Collaborator{
		{ID: "u1", Name: "Ada Lovelace", Email: "ada@example.com"},
	})
	if !found || id != "u1" || len(candidates) != 0 {
		t.Fatalf("unexpected match: id=%q candidates=%#v found=%v", id, candidates, found)
	}
}

func TestMatchCollaboratorIDAmbiguous(t *testing.T) {
	id, candidates, found := MatchCollaboratorID("ada", []Collaborator{
		{ID: "u1", Name: "Ada Lovelace", Email: "ada@example.com"},
		{ID: "u2", Name: "Ada Byron", Email: "ab@example.com"},
	})
	if found || id != "" || len(candidates) < 2 {
		t.Fatalf("unexpected result: id=%q candidates=%#v found=%v", id, candidates, found)
	}
}

func TestMatchCollaboratorIDPrecedence(t *testing.T) {
	people := []Collaborator{
		{ID: "partial", Name: "Alexandra"},
		{ID: "a", Name: "Alex", Email: "a@example.com"},
		{ID: "b", Name: "ALEX", Email: "b@example.com"},
	}
	id, matches, found := MatchCollaboratorID(" alex ", people)
	if id != "" || found || len(matches) != 2 || matches[0].Name != "Alex <a@example.com>" || matches[1].Name != "ALEX <b@example.com>" {
		t.Fatalf("unexpected ambiguity: %q %+v %v", id, matches, found)
	}
	people = append(people, Collaborator{ID: "last", Email: "alex"})
	if id, matches, found := MatchCollaboratorID("Alex", people); !found || id != "last" || matches != nil {
		t.Fatalf("email must win: %q %+v %v", id, matches, found)
	}
}

func TestUniqueCollaboratorNameAllocations(t *testing.T) {
	people := []Collaborator{{ID: "1", Name: "Alexandra"}, {ID: "2", Name: "Alex"}}
	allocs := testing.AllocsPerRun(100, func() {
		if id, _, ok := MatchCollaboratorID("ALEX", people); !ok || id != "2" {
			t.Fatal(id, ok)
		}
	})
	if allocs != 0 {
		t.Fatalf("unique exact name allocated %.2f times, want zero", allocs)
	}
}
