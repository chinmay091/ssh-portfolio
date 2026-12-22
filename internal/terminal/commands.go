// Package terminal implements the portfolio's commands and the
// interactive prompt that runs them.
//
// Every command renders profile data to text. Nothing a visitor types is
// ever passed to a shell, a file path or another process: it is only
// compared with the names in the command table and the project list.
package terminal

import (
	"fmt"
	"io"
	"strings"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

type command struct {
	name    string
	args    string // shown in help, e.g. "<name>"
	help    string
	aliases []string
	run     func(pg *page, p *profile.Profile, args []string) error
}

// commands is the complete list of what a visitor can run, in help order.
var commands []command

// Filled in by init because help itself lists the commands.
func init() {
	commands = []command{
		{name: "about", help: "Who I am, education, activities, hobbies", run: about},
		{name: "projects", args: "[name]", help: "What I've built, with measured results", run: projects},
		{name: "experience", help: "Where I've worked", run: experience},
		{name: "skills", help: "Languages, databases, cloud, tools", run: skills},
		{name: "resume", help: "All of it on one page", run: resume},
		{name: "contact", help: "Email, LinkedIn, GitHub", run: contact},
		{name: "help", help: "This list", aliases: []string{"ls", "?"}, run: help},
		{name: "exit", help: "Leave (or Ctrl+D)", aliases: []string{"quit", "q", "logout"}, run: leave},
	}
}

// Run executes one command line and writes its output to w. An empty line
// prints the welcome page. The error is meant to be shown to the visitor.
func Run(w io.Writer, p *profile.Profile, line string, width int, color bool) error {
	pg := newPage(width, color)
	if err := dispatch(pg, p, strings.Fields(line)); err != nil {
		return err
	}
	_, _ = io.WriteString(w, pg.b.String()) // a failed write means the visitor left
	return nil
}

func dispatch(pg *page, p *profile.Profile, words []string) error {
	if len(words) == 0 {
		welcome(pg, p)
		return nil
	}
	if c := findCommand(words[0]); c != nil {
		return c.run(pg, p, words[1:])
	}
	// "viaggio" works as well as "projects viaggio", but only in full: "ex"
	// is more likely an attempt at exit than at expenseease.
	if pr := findProject(p, words); pr != nil && strings.EqualFold(pr.Slug, strings.Join(words, "-")) {
		project(pg, pr)
		return nil
	}
	return fmt.Errorf("unknown command %s. Try: %s", quote(words[0]), strings.Join(commandNames(), ", "))
}

// findCommand accepts a name, an alias or an unambiguous prefix ("exp").
func findCommand(word string) *command {
	word = strings.ToLower(word)
	var match *command
	for i := range commands {
		c := &commands[i]
		if word == c.name {
			return c
		}
		for _, a := range c.aliases {
			if word == a {
				return c
			}
		}
		if strings.HasPrefix(c.name, word) {
			if match != nil {
				return nil
			}
			match = c
		}
	}
	return match
}

// findProject accepts a slug, the same words separated by spaces, or an
// unambiguous prefix.
func findProject(p *profile.Profile, words []string) *profile.Project {
	want := strings.ToLower(strings.Join(words, "-"))
	var match *profile.Project
	for i := range p.Projects {
		pr := &p.Projects[i]
		if want == pr.Slug {
			return pr
		}
		if strings.HasPrefix(pr.Slug, want) {
			if match != nil {
				return nil
			}
			match = pr
		}
	}
	return match
}

func commandNames() []string {
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = c.name
	}
	return names
}

func projectNames(p *profile.Profile) []string {
	names := make([]string, len(p.Projects))
	for i, pr := range p.Projects {
		names[i] = pr.Slug
	}
	return names
}

// quote makes visitor input safe to echo back: %q escapes control
// characters, and the length is capped.
func quote(s string) string {
	if r := []rune(s); len(r) > 32 {
		s = string(r[:32]) + "..."
	}
	return fmt.Sprintf("%q", s)
}

// complete extends the text before the cursor as far as the matching
// commands or project names agree. It returns line unchanged if it can't.
func complete(p *profile.Profile, line string) string {
	start := strings.LastIndex(line, " ") + 1
	word := strings.ToLower(line[start:])

	var options []string
	switch before := strings.Fields(line[:start]); {
	case len(before) == 0 && word != "":
		options = append(commandNames(), projectNames(p)...)
	case len(before) == 1:
		if c := findCommand(before[0]); c != nil && c.name == "projects" {
			options = projectNames(p)
		}
	}

	common := ""
	for _, o := range options {
		if !strings.HasPrefix(o, word) {
			continue
		}
		if common == "" {
			common = o
		}
		for !strings.HasPrefix(o, common) {
			common = common[:len(common)-1]
		}
	}
	if len(common) <= len(word) {
		return line
	}
	return line[:start] + common
}
