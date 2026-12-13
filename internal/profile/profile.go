// Package profile defines the portfolio data model and its data sources.
//
// The JSON schema mirrors data/portfolio.json, the single source of truth
// shared with the website. Optional fields (cgpa, live_url) are supported
// here and simply ignored by the website; when they appear in the source
// data they are shown in the terminal UI.
package profile

import "strings"

// Profile is the complete portfolio document.
type Profile struct {
	Meta       Meta         `json:"meta"`
	Person     Person       `json:"profile"`
	Metrics    []Metric     `json:"metrics"`
	Experience []Experience `json:"experience"`
	Projects   []Project    `json:"projects"`
	Skills     []SkillGroup `json:"skills"`
	Education  []Education  `json:"education"`
	Activities []Activity   `json:"extracurriculars"`
}

// Meta holds site metadata. SiteURL is the base URL of the deployed
// website, used to build the public resume PDF link.
type Meta struct {
	SiteURL string `json:"site_url"`
	Version string `json:"version"`
	Updated string `json:"updated"`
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

// Metric is a single highlighted result (value + label).
type Metric struct {
	Value string `json:"value"`
	Label string `json:"label"`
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

// Activity is one extracurricular engagement.
type Activity struct {
	Org      string `json:"org"`
	Role     string `json:"role"`
	Location string `json:"location"`
	Dates    string `json:"dates"`
}

// ResumeURL returns the public HTTPS URL of the resume PDF, or "" when the
// source data does not define a site URL or resume file.
func (p *Profile) ResumeURL() string {
	if p.Meta.SiteURL == "" || p.Person.Resume == "" {
		return ""
	}
	return strings.TrimRight(p.Meta.SiteURL, "/") + "/" + strings.TrimLeft(p.Person.Resume, "/")
}
