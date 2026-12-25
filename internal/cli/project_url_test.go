package cli

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/authorization"
)

func projectURLContext(projects []api.Project) *Context {
	ctx := projectResolutionContext(projects)
	ctx.Token = "token"
	ctx.Client = api.NewClient("https://example.invalid", ctx.Token, time.Second, authorization.Resolve(nil, "credentials", true))
	return ctx
}

const projectURLPrefix = "https://app.todoist.com/app/project/"

func TestProjectURLFallback(t *testing.T) {
	ctx := projectURLContext([]api.Project{
		{ID: "1", Name: "Home"}, {ID: "2", Name: "Home!!"}, {ID: "3", Name: "---Home 123  "},
		{ID: "4", Name: "Kitchen"}, {ID: "5", Name: "İnbox"}, {ID: "6", Name: "Hi 世界 there"}, {ID: "7", Name: "Room A12"},
	})
	for _, tc := range []struct{ segment, id, want string }{
		{"home-123-7", "7", "id:7"},
		{"home-99", "99", "id:99"},
		{"home-123-456", "456", "---Home 123  "},
		{"--KITCHEN--99", "99", "Kitchen"},
		{"inbox-99999999999999999999999", "unknown", "İnbox"},
		{"hi%2Dthere-99/details?key=1", "99", "Hi 世界 there"},
		{"room-a12", "a12", "Room A12"},
		{"kitchen-１２", "１２", "id:１２"},
		{"kitchen-99-", "99", "id:99"},
		{"%ZZ", "99", "id:99"},
		{"-99", "99", "id:99"},
	} {
		got, err := resolveProjectRefFromURL(ctx, projectURLPrefix+tc.segment, tc.id)
		if err != nil || got != tc.want {
			t.Errorf("%q got %q, %v, want %q", tc.segment, got, err, tc.want)
		}
	}
}

func projectURLFixture(n int, title string) *Context {
	projects := make([]api.Project, n)
	for i := range projects {
		projects[i] = api.Project{ID: fmt.Sprintf("p%04d", i), Name: title + fmt.Sprint(i)}
	}
	projects[n-1].Name = "Home improvements"
	return projectURLContext(projects)
}

func TestProjectURLFallbackAllocations(t *testing.T) {
	ctx := projectURLFixture(200, "Client ")
	allocs := testing.AllocsPerRun(30, func() {
		if got, err := resolveProjectRefFromURL(ctx, projectURLPrefix+"home-improvements-99999", "99999"); err != nil || got != "Home improvements" {
			t.Fatal(got, err)
		}
	})
	// Parsing the URL has a fixed cost. Avoid allocating for each project.
	if allocs > 12 {
		t.Fatalf("%.0f allocations for one lookup, want <=12", allocs)
	}
}

func BenchmarkProjectURLResolution(b *testing.B) {
	for _, tc := range []struct{ name, title, id, want string }{
		{"direct", "Client ", "p0000", "id:p0000"},
		{"short", "Client ", "99999", "Home improvements"},
		{"prefix", "Home improvements ", "99999", "Home improvements"},
		{"long", strings.Repeat("Client Δοκιμή 計画 ", 5), "99999", "Home improvements"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			ctx := projectURLFixture(500, tc.title)
			raw := projectURLPrefix + "home-improvements-" + tc.id
			b.ReportAllocs()
			for b.Loop() {
				if got, err := resolveProjectRefFromURL(ctx, raw, tc.id); err != nil || got != tc.want {
					b.Fatal(got, err)
				}
			}
		})
	}
}

// Reference implementation for comparison with the streaming matcher.
func referenceProjectSlug(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func FuzzProjectSlug(f *testing.F) {
	for _, name := range []string{"", "--", "  Home 123 ", "Kitchen", "İnbox", "Hi 世界 there", "αβ Γ", "a\xffb", "Hello!!--world", "🌼a9"} {
		f.Add(name, "home")
	}
	f.Fuzz(func(t *testing.T, name, slug string) {
		want := referenceProjectSlug(name)
		if !matchesProjectSlug(name, want) || matchesProjectSlug(name, slug) != (want == slug) {
			t.Fatalf("name %q, slug %q, expected normalized name %q", name, slug, want)
		}
	})
}
