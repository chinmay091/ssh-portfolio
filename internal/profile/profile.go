// Package profile defines the portfolio data model and its data sources.
//
// Everything shown to visitors comes from data/profile.json. Empty fields
// are left out of the output, and unknown fields are ignored.
package profile

import "strings"

// Profile is the complete portfolio document.
type Profile struct {
	Meta       Meta         `json:"meta"`
	Person     Person       `json:"profile"`
	Experience []Experience `json:"experience"`
	Projects   []Project    `json:"projects"`
	Skills     []SkillGroup `json:"skills"`
	Education  []Education  `json:"education"`
	Activities []Activity   `json:"extracurriculars"`
	Hobbies    []Hobby      `json:"hobbies"`
}

// Meta holds links about the portfolio itself. SiteURL is also the base of
// the resume PDF link; SSHHost is the public host name shown in help.
type Meta struct {
	SiteURL   string `json:"site_url"`
	SSHHost   string `json:"ssh_host"`
	SourceURL string `json:"source_url"`
}

// Person is the identity block.
type Person struct {
	Name         string  `json:"name"`
	Role         string  `json:"role"`
	Summary      string  `json:"summary"`
	Location     string  `json:"location"`
	Availability string  `json:"availability"`
	Resume       string  `json:"resume"`
	Contact      Contact `json:"contact"`
}

// Contact holds the public contact details.
type Contact struct {
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	LinkedIn string `json:"linkedin"`
	GitHub   string `json:"github"`
}

// Experience is one role at a company.
type Experience struct {
	Company  string   `json:"company"`
	Role     string   `json:"role"`
	Location string   `json:"location"`
	Dates    string   `json:"dates"`
	Points   []string `json:"points"`
}

// Project is one portfolio project. LiveURL is optional.
type Project struct {
	Slug         string   `json:"slug"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Repo         string   `json:"repo"`
	LiveURL      string   `json:"live_url"`
	Stack        []string `json:"stack"`
	Metrics      []string `json:"metrics"`
	Architecture []string `json:"architecture"`
}

// SkillGroup is one categorized skill section.
type SkillGroup struct {
	Group string   `json:"group"`
	Items []string `json:"items"`
}

// Education is one degree. CGPA is optional.
type Education struct {
	School   string `json:"school"`
	Degree   string `json:"degree"`
	Location string `json:"location"`
	Dates    string `json:"dates"`
	CGPA     string `json:"cgpa"`
}

// Activity is one extracurricular role.
type Activity struct {
	Org   string `json:"org"`
	Role  string `json:"role"`
	Dates string `json:"dates"`
}

// Hobby is one interest. URL is optional, e.g. a page with photos.
type Hobby struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ResumeURL returns the public HTTPS URL of the resume PDF, or "" when the
// source data does not define a site URL or resume file.
func (p *Profile) ResumeURL() string {
	if p.Meta.SiteURL == "" || p.Person.Resume == "" {
		return ""
	}
	return strings.TrimRight(p.Meta.SiteURL, "/") + "/" + strings.TrimLeft(p.Person.Resume, "/")
}
