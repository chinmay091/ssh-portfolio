package terminal

import (
	"fmt"
	"strings"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

// welcome is the first thing a visitor sees. It has to fit in 80x24
// together with the prompt.
func welcome(pg *page, p *profile.Profile) {
	identity(pg, p)
	pg.blank()
	pg.para(p.Person.Summary)
	pg.blank()
	_ = help(pg, p, nil)
}

func identity(pg *page, p *profile.Profile) {
	pg.heading(p.Person.Name)
	pg.text("", "", joinNonEmpty(" · ", p.Person.Role, p.Person.Location, p.Person.Availability), styleDim)
}

func help(pg *page, p *profile.Profile, _ []string) error {
	for _, c := range commands {
		pg.text("  "+pad(strings.TrimSpace(c.name+" "+c.args), 18), styleKey, c.help, "")
	}
	host := p.Meta.SSHHost
	if host == "" {
		host = "<this host>"
	}
	pg.blank()
	pg.text("", "", "Tab completes. No prompt needed either: ssh "+host+" resume | less", styleDim)
	return nil
}

func about(pg *page, p *profile.Profile, _ []string) error {
	identity(pg, p)
	pg.blank()
	pg.para(p.Person.Summary)
	pg.blank()
	education(pg, p)
	activities(pg, p)
	hobbies(pg, p)
	if p.Meta.SourceURL != "" {
		pg.blank()
		pg.heading("This server")
		pg.para("A Go program that speaks SSH and only knows the commands in help. There is no shell behind it.")
		pg.link("Code", p.Meta.SourceURL)
	}
	return nil
}

func education(pg *page, p *profile.Profile) {
	pg.heading("Education")
	for _, e := range p.Education {
		pg.text("", "", e.Degree, styleName)
		cgpa := ""
		if e.CGPA != "" {
			cgpa = "CGPA " + e.CGPA
		}
		pg.text("", "", joinNonEmpty(" · ", e.School, e.Dates, cgpa), styleDim)
	}
}

func activities(pg *page, p *profile.Profile) {
	if len(p.Activities) == 0 {
		return
	}
	pg.blank()
	pg.heading("Activities")
	for _, a := range p.Activities {
		pg.text("", "", a.Role, styleName)
		pg.text("", "", joinNonEmpty(" · ", a.Org, a.Dates), styleDim)
	}
}

// hobbies lists the names on one line, then the links of those that have one.
func hobbies(pg *page, p *profile.Profile) {
	if len(p.Hobbies) == 0 {
		return
	}
	pg.blank()
	pg.heading("Hobbies")
	names := make([]string, len(p.Hobbies))
	for i, h := range p.Hobbies {
		names[i] = h.Name
	}
	pg.para(strings.Join(names, ", "))
	for _, h := range p.Hobbies {
		pg.link(h.Name, h.URL)
	}
}

func projects(pg *page, p *profile.Profile, args []string) error {
	if len(args) > 0 {
		pr := findProject(p, args)
		if pr == nil {
			return fmt.Errorf("no project %s. Try: %s",
				quote(strings.Join(args, " ")), strings.Join(projectNames(p), ", "))
		}
		project(pg, pr)
		return nil
	}
	for _, pr := range p.Projects {
		pg.b.WriteString(pg.style(styleKey, pr.Slug) + "\n")
		pg.text("  ", "", pr.Description, "")
		pg.text("  ", "", strings.Join(pr.Stack, ", "), styleDim)
	}
	if len(p.Projects) > 0 {
		pg.blank()
		pg.text("", "", "Results, design and code: projects "+p.Projects[0].Slug, styleDim)
	}
	return nil
}

func project(pg *page, pr *profile.Project) {
	pg.heading(pr.Name)
	pg.para(pr.Description)
	if len(pr.Metrics) > 0 {
		pg.blank()
		for _, m := range pr.Metrics {
			pg.bullet(m)
		}
	}
	if len(pr.Architecture) > 0 {
		pg.blank()
		pg.heading("How it works")
		for _, a := range pr.Architecture {
			pg.text("  ", "", a, "")
		}
	}
	pg.blank()
	pg.field("Stack", strings.Join(pr.Stack, ", "))
	pg.link("Code", pr.Repo)
	pg.link("Live", pr.LiveURL)
}

func experience(pg *page, p *profile.Profile, _ []string) error {
	for i, e := range p.Experience {
		if i > 0 {
			pg.blank()
		}
		pg.text("", "", joinNonEmpty(" · ", e.Company, e.Role), styleName)
		pg.text("", "", joinNonEmpty(" · ", e.Dates, e.Location), styleDim)
		for _, pt := range e.Points {
			pg.bullet(pt)
		}
	}
	return nil
}

func skills(pg *page, p *profile.Profile, _ []string) error {
	for _, g := range p.Skills {
		pg.text(pad(g.Group, 12), styleKey, strings.Join(g.Items, ", "), "")
	}
	return nil
}

func contact(pg *page, p *profile.Profile, _ []string) error {
	c := p.Person.Contact
	pg.link("Email", c.Email)
	pg.link("Phone", c.Phone)
	pg.link("LinkedIn", c.LinkedIn)
	pg.link("GitHub", c.GitHub)
	pg.link("Website", p.Meta.SiteURL)
	pg.link("Resume", p.ResumeURL())
	return nil
}

func resume(pg *page, p *profile.Profile, _ []string) error {
	identity(pg, p)
	_ = contact(pg, p, nil)
	pg.blank()
	pg.para(p.Person.Summary)
	pg.blank()
	pg.heading("Experience")
	_ = experience(pg, p, nil)
	pg.blank()
	pg.heading("Projects")
	for _, pr := range p.Projects {
		pg.text("", "", pr.Name, styleName)
		pg.para(pr.Description)
		if len(pr.Metrics) > 0 {
			pg.bullet(pr.Metrics[0])
		}
		pg.link("  Code", pr.Repo)
	}
	pg.blank()
	pg.heading("Skills")
	_ = skills(pg, p, nil)
	pg.blank()
	education(pg, p)
	activities(pg, p)
	hobbies(pg, p)
	return nil
}

func leave(pg *page, p *profile.Profile, _ []string) error {
	pg.para(joinNonEmpty(" ", "Thanks for visiting.", p.Person.Contact.Email))
	return nil
}

func joinNonEmpty(sep string, parts ...string) string {
	var out []string
	for _, s := range parts {
		if s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, sep)
}
