package terminal

import (
	"strings"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

// lineKind controls how a content line is styled in the view.
type lineKind int

const (
	kPlain   lineKind = iota // default body text
	kDim                     // secondary text
	kHeading                 // section sub-heading
	kValue                   // emphasized value
	kLink                    // clickable URL (text = display, url = target)
	kSpace                   // blank line
	kPre                     // preformatted (architecture diagrams): hard-break only
)

// contentLine is one logical line of section content, styled by the view.
type contentLine struct {
	kind lineKind
	text string
	url  string // target when kind == kLink
}

func plain(texts ...string) contentLine {
	return contentLine{kind: kPlain, text: strings.Join(texts, " ")}
}
func dim(texts ...string) contentLine { return contentLine{kind: kDim, text: strings.Join(texts, " ")} }
func heading(texts ...string) contentLine {
	return contentLine{kind: kHeading, text: strings.Join(texts, " ")}
}
func value(texts ...string) contentLine {
	return contentLine{kind: kValue, text: strings.Join(texts, " ")}
}
func link(url, text string) contentLine { return contentLine{kind: kLink, text: text, url: url} }
func space() contentLine                { return contentLine{kind: kSpace} }
func pre(text string) contentLine       { return contentLine{kind: kPre, text: text} }

// skillsContent renders skills grouped by category.
func skillsContent(p *profile.Profile) []contentLine {
	var out []contentLine
	for _, g := range p.Skills {
		out = append(out, heading(g.Group))
		out = append(out, plain(strings.Join(g.Items, ", ")))
		out = append(out, space())
	}
	return out
}

// educationContent renders degrees with CGPA when provided.
func educationContent(p *profile.Profile) []contentLine {
	var out []contentLine
	for _, e := range p.Education {
		out = append(out, value(e.Degree))
		meta := e.School
		if e.Location != "" {
			meta = e.Location + " · " + meta
		}
		if meta != "" {
			out = append(out, dim(meta))
		}
		line := e.Dates
		if e.CGPA != "" {
			line = e.Dates + "   CGPA: " + e.CGPA
		}
		if line != "" {
			out = append(out, dim(line))
		}
		out = append(out, space())
	}
	return out
}

// resumeContent renders a text resume plus a link to the PDF.
func resumeContent(p *profile.Profile) []contentLine {
	var out []contentLine
	out = append(out, value(p.Person.Name+" — "+p.Person.Role))
	if p.Person.Location != "" {
		out = append(out, dim(p.Person.Location))
	}
	out = append(out, space(), plain(p.Person.Summary), space())

	if len(p.Experience) > 0 {
		out = append(out, heading("Experience"))
		for _, e := range p.Experience {
			out = append(out, value(e.Company+" — "+e.Role))
			out = append(out, dim(e.Dates))
			for _, pt := range e.Points {
				out = append(out, plain("  • "+pt))
			}
			out = append(out, space())
		}
	}
	if len(p.Education) > 0 {
		out = append(out, heading("Education"))
		for _, e := range p.Education {
			line := e.Degree + " — " + e.School
			if e.CGPA != "" {
				line += " (CGPA " + e.CGPA + ")"
			}
			out = append(out, value(line))
			out = append(out, dim(e.Dates))
			out = append(out, space())
		}
	}
	if len(p.Skills) > 0 {
		out = append(out, heading("Skills"))
		for _, g := range p.Skills {
			out = append(out, plain(g.Group+": "+strings.Join(g.Items, ", ")))
		}
		out = append(out, space())
	}
	if u := p.ResumeURL(); u != "" {
		out = append(out, heading("Resume PDF"))
		out = append(out, link(u, u))
	}
	return out
}

// contactContent renders contact details with clickable links.
func contactContent(p *profile.Profile) []contentLine {
	c := p.Person.Contact
	var out []contentLine
	out = append(out, heading("How to reach me"), space())
	if c.Email != "" {
		out = append(out, plain("Email", c.Email))
	}
	if c.Phone != "" {
		out = append(out, plain("Phone", c.Phone))
	}
	if c.LinkedIn != "" {
		out = append(out, link(c.LinkedIn, "LinkedIn  "+c.LinkedIn))
	}
	if c.GitHub != "" {
		out = append(out, link(c.GitHub, "GitHub    "+c.GitHub))
	}
	if p.Meta.SiteURL != "" {
		out = append(out, link(p.Meta.SiteURL, "Website   "+p.Meta.SiteURL))
	}
	out = append(out, space(), dim(p.Person.Availability))
	return out
}

// aboutContent renders the About section: summary + highlights.
func aboutContent(p *profile.Profile) []contentLine {
	var out []contentLine
	out = append(out, heading("Summary"), space())
	out = append(out, plain(p.Person.Summary), space())
	if len(p.Metrics) > 0 {
		out = append(out, heading("Highlights"))
		for _, m := range p.Metrics {
			out = append(out, value("• "+m.Value+"  "+m.Label))
		}
		out = append(out, space())
	}
	out = append(out, dim("Status: "+p.Person.Availability))
	return out
}

// experienceContent renders every role, most recent first (data order).
func experienceContent(p *profile.Profile) []contentLine {
	var out []contentLine
	for _, e := range p.Experience {
		subject := e.Role
		if e.Company != "" {
			subject = e.Company + " — " + e.Role
		}
		out = append(out, value(subject))
		meta := e.Dates
		if e.Location != "" {
			meta = e.Location + " · " + meta
		}
		if meta != "" {
			out = append(out, dim(meta))
		}
		for _, pt := range e.Points {
			out = append(out, plain("  • "+pt))
		}
		out = append(out, space())
	}
	return out
}

// projectsContent renders the project list: one block per project.
// The view adds the cursor marker to the selected block's first line.
func projectsContent(p *profile.Profile) [][]contentLine {
	var out [][]contentLine
	for _, pr := range p.Projects {
		var block []contentLine
		block = append(block, value(pr.Name))
		block = append(block, plain(pr.Description))
		if len(pr.Stack) > 0 {
			block = append(block, dim("Stack: "+strings.Join(pr.Stack, ", ")))
		}
		block = append(block, dim("Enter for details"))
		out = append(out, block)
	}
	return out
}

// projectDetailContent renders a single project.
func projectDetailContent(p *profile.Profile, i int) []contentLine {
	pr := p.Projects[i]
	var out []contentLine
	out = append(out, value(pr.Name), space(), plain(pr.Description), space())
	if len(pr.Metrics) > 0 {
		out = append(out, heading("Highlights"))
		for _, m := range pr.Metrics {
			out = append(out, plain("  • "+m))
		}
		out = append(out, space())
	}
	if len(pr.Architecture) > 0 {
		out = append(out, heading("Technical Architecture"))
		// Architecture is a preformatted diagram: keep alignment intact
		// (no word reflow), hard-breaking only if a line is too wide.
		for _, a := range pr.Architecture {
			out = append(out, pre(a))
		}
		out = append(out, space())
	}
	if len(pr.Stack) > 0 {
		out = append(out, heading("Stack"))
		out = append(out, plain(strings.Join(pr.Stack, ", ")), space())
	}
	if pr.Repo != "" {
		out = append(out, heading("Links"))
		out = append(out, link(pr.Repo, "GitHub: "+pr.Repo))
	}
	if pr.LiveURL != "" {
		out = append(out, link(pr.LiveURL, "Live: "+pr.LiveURL))
	}
	return out
}
