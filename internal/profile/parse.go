package profile

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Parse decodes and validates a portfolio document. Every string field is
// sanitized (ANSI escapes and control characters stripped) before it is
// trusted for terminal rendering.
func Parse(data []byte) (*Profile, error) {
	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("profile: invalid JSON: %w", err)
	}
	p.sanitize()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return &p, nil
}

// Validate reports structurally broken profiles.
func (p *Profile) Validate() error {
	if strings.TrimSpace(p.Person.Name) == "" {
		return fmt.Errorf("profile: missing profile.name")
	}
	return nil
}

// sanitize strips terminal escape sequences and control characters from
// every user-visible string in the document.
func (p *Profile) sanitize() {
	s := Sanitize
	p.Meta.SiteURL = s(p.Meta.SiteURL)
	p.Meta.SSHHost = s(p.Meta.SSHHost)
	p.Meta.SourceURL = s(p.Meta.SourceURL)

	p.Person.Name = s(p.Person.Name)
	p.Person.Role = s(p.Person.Role)
	p.Person.Summary = s(p.Person.Summary)
	p.Person.Location = s(p.Person.Location)
	p.Person.Availability = s(p.Person.Availability)
	p.Person.Resume = s(p.Person.Resume)
	p.Person.Contact.Phone = s(p.Person.Contact.Phone)
	p.Person.Contact.Email = s(p.Person.Contact.Email)
	p.Person.Contact.LinkedIn = s(p.Person.Contact.LinkedIn)
	p.Person.Contact.GitHub = s(p.Person.Contact.GitHub)

	for i := range p.Experience {
		e := &p.Experience[i]
		e.Company, e.Role, e.Location, e.Dates = s(e.Company), s(e.Role), s(e.Location), s(e.Dates)
		for j, pt := range e.Points {
			e.Points[j] = s(pt)
		}
	}
	for i := range p.Projects {
		pr := &p.Projects[i]
		pr.Slug, pr.Name, pr.Description, pr.Repo, pr.LiveURL =
			s(pr.Slug), s(pr.Name), s(pr.Description), s(pr.Repo), s(pr.LiveURL)
		// Visitors' input is compared in lower case, with - between words.
		pr.Slug = strings.ToLower(strings.Join(strings.Fields(pr.Slug), "-"))
		for j, v := range pr.Stack {
			pr.Stack[j] = s(v)
		}
		for j, v := range pr.Metrics {
			pr.Metrics[j] = s(v)
		}
		for j, v := range pr.Architecture {
			pr.Architecture[j] = s(v)
		}
	}
	for i := range p.Skills {
		g := &p.Skills[i]
		g.Group = s(g.Group)
		for j, v := range g.Items {
			g.Items[j] = s(v)
		}
	}
	for i := range p.Activities {
		a := &p.Activities[i]
		a.Org, a.Role, a.Dates = s(a.Org), s(a.Role), s(a.Dates)
	}
	for i := range p.Hobbies {
		h := &p.Hobbies[i]
		h.Name, h.URL = s(h.Name), s(h.URL)
	}
	for i := range p.Education {
		e := &p.Education[i]
		e.School, e.Degree, e.Location, e.Dates, e.CGPA =
			s(e.School), s(e.Degree), s(e.Location), s(e.Dates), s(e.CGPA)
	}
}
