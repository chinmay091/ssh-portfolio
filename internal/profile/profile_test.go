package profile

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// sample is a minimal but complete portfolio document.
const sample = `{
  "meta": {"site_url": "https://example.dev/", "version": "1.0", "updated": "2026-01-01"},
  "profile": {
    "name": "Chinmay Shinde",
    "role": "Backend Engineer | AI Engineer",
    "summary": "Backend engineer working on LLM systems.",
    "location": "Mumbai, India",
    "availability": "Open to opportunities",
    "resume": "resume/chinmay-shinde.pdf",
    "contact": {
      "phone": "+91 89999 86125",
      "email": "me@chinmay.dev",
      "linkedin": "https://linkedin.com/in/chinmay-shinde",
      "github": "https://github.com/chinmay091"
    }
  },
  "metrics": [{"value": "4+", "label": "Years of experience"}],
  "experience": [{
    "company": "TCS", "role": "Backend Engineer",
    "location": "Mumbai, India", "dates": "2024 - Present",
    "points": ["Built Go APIs serving 1M requests/day"]
  }],
  "projects": [{
    "slug": "llm-gateway", "name": "LLM Gateway",
    "description": "Unified gateway for LLM APIs.",
    "repo": "https://github.com/chinmay091/llm-gateway",
    "live_url": "https://llm-gateway.example.dev",
    "stack": ["Go", "PostgreSQL"],
    "metrics": ["42x faster"],
    "architecture": ["Stateless Go service"]
  }],
  "skills": [{"group": "Backend", "items": ["Go", "Node.js"]}],
  "education": [{
    "school": "Pune University", "degree": "B.E. Computer",
    "location": "Pune, India", "dates": "2020 - 2024", "cgpa": "8.71"
  }],
  "extracurriculars": [{
    "org": "Google Developer Student Club", "role": "Web Lead",
    "location": "Pune, India", "dates": "2022 - 2023"
  }]
}`

func mustParse(t *testing.T, data string) *Profile {
	t.Helper()
	p, err := Parse([]byte(data))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return p
}

func TestParseValid(t *testing.T) {
	p := mustParse(t, sample)
	if p.Person.Name != "Chinmay Shinde" {
		t.Errorf("name = %q", p.Person.Name)
	}
	if p.Person.Contact.Email != "me@chinmay.dev" {
		t.Errorf("email = %q", p.Person.Contact.Email)
	}
	if len(p.Experience) != 1 || p.Experience[0].Company != "TCS" {
		t.Errorf("experience = %+v", p.Experience)
	}
	if len(p.Projects) != 1 || p.Projects[0].LiveURL == "" {
		t.Errorf("projects = %+v", p.Projects)
	}
	if len(p.Education) != 1 || p.Education[0].CGPA != "8.71" {
		t.Errorf("education = %+v", p.Education)
	}
}

func TestParseStripsEscapeSequences(t *testing.T) {
	// A compromised/malformed data source must not be able to inject
	// terminal escapes into the UI. \u001b is the JSON form of ESC.
	evil := `{"profile": {"name": "Chinmay\u001b[31m RED\u001b[0m\u0007", "summary": "ok"}}`
	p, err := Parse([]byte(evil))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if strings.ContainsRune(p.Person.Name, '\x1b') {
		t.Errorf("ESC not stripped: %q", p.Person.Name)
	}
	if p.Person.Name != "Chinmay RED" {
		t.Errorf("name = %q", p.Person.Name)
	}
}

func TestSanitizeKeepsNewlinesAndStripsControls(t *testing.T) {
	got := Sanitize("a\x00b\nc\x1b[2Jd")
	if got != "ab\ncd" {
		t.Errorf("Sanitize = %q", got)
	}
}

func TestSlugsMatchWhatVisitorsType(t *testing.T) {
	p := mustParse(t, `{"profile": {"name": "x"}, "projects": [{"slug": " My App "}]}`)
	if got := p.Projects[0].Slug; got != "my-app" {
		t.Errorf("slug = %q, want my-app", got)
	}
}

func TestParseRejectsInvalidJSON(t *testing.T) {
	if _, err := Parse([]byte("{nope")); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestParseRejectsMissingName(t *testing.T) {
	if _, err := Parse([]byte(`{"profile": {"role": "x"}}`)); err == nil {
		t.Fatal("expected error for missing name")
	}
}

func TestResumeURL(t *testing.T) {
	p := mustParse(t, sample)
	if got := p.ResumeURL(); got != "https://example.dev/resume/chinmay-shinde.pdf" {
		t.Errorf("ResumeURL = %q", got)
	}
	empty, _ := Parse([]byte(`{"profile": {"name": "x"}}`))
	if empty.ResumeURL() != "" {
		t.Errorf("expected empty resume URL")
	}
}

func TestFileSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.json")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	src := &FileSource{Path: path}
	p, err := src.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if p.Person.Name != "Chinmay Shinde" {
		t.Errorf("name = %q", p.Person.Name)
	}
	missing := &FileSource{Path: filepath.Join(t.TempDir(), "nope.json")}
	if _, err := missing.Load(context.Background()); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestHTTPSourceFetchAndCache(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte(sample))
	}))
	defer srv.Close()

	src := NewHTTPSource(srv.URL, 5*time.Second, time.Minute)
	p, err := src.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if p.Person.Name != "Chinmay Shinde" {
		t.Errorf("name = %q", p.Person.Name)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	// Second load within TTL must hit the cache.
	if _, err := src.Load(context.Background()); err != nil {
		t.Fatalf("Load (cached): %v", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (cache)", calls)
	}
}

func TestKeepFresh(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 { // one failure must not stop the refreshing
			http.Error(w, "bad", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(sample))
	}))
	defer srv.Close()

	src := NewHTTPSource(srv.URL, 5*time.Second, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		src.KeepFresh(ctx, 10*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	for deadline := time.Now().Add(5 * time.Second); calls.Load() < 4 && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	n := calls.Load()
	if n < 4 {
		t.Fatalf("calls = %d, want at least 4", n)
	}
	// The refreshed copy is what visitors get.
	if _, err := src.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if calls.Load() != n {
		t.Error("Load fetched again instead of using the refreshed copy")
	}
}

func TestHTTPSourceRejectsMalformed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "bad", http.StatusNotFound)
	}))
	defer srv.Close()
	src := NewHTTPSource(srv.URL, 5*time.Second, time.Minute)
	if _, err := src.Load(context.Background()); err == nil {
		t.Fatal("expected error for HTTP 404")
	}
}

func TestSourceFallsBackToFile(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "profile.json")
	if err := os.WriteFile(filePath, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	// HTTP source pointed at a dead port.
	bad := NewHTTPSource("http://127.0.0.1:1", 200*time.Millisecond, time.Minute)
	src := NewSource(bad, &FileSource{Path: filePath}, nil)
	p, err := src.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if p.Person.Name != "Chinmay Shinde" {
		t.Errorf("name = %q", p.Person.Name)
	}
}
