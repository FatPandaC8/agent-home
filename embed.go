// Package agenthome holds the resources that ship inside the pok binary, so
// a project can adopt the template without cloning agent-home.
package agenthome

import (
	"embed"
	"io/fs"
)

// all: keeps dot directories such as .github, which embed skips by default.
//
//go:embed all:templates/engineering
var templates embed.FS

//go:embed all:templates/research
var researchTemplates embed.FS

//go:embed skills
var skills embed.FS

//go:embed workflows
var workflows embed.FS

// EngineeringTemplate returns the engineering template rooted at its own
// directory: paths look like "AGENTS.md" and "project-knowledge/overview.md".
func EngineeringTemplate() fs.FS {
	sub, err := fs.Sub(templates, "templates/engineering")
	if err != nil {
		panic(err) // the path is a compile-time constant checked by go:embed
	}
	return sub
}

// ResearchTemplate returns the research template rooted at its own directory.
func ResearchTemplate() fs.FS {
	sub, err := fs.Sub(researchTemplates, "templates/research")
	if err != nil {
		panic(err)
	}
	return sub
}

// Skills returns agent-home's skills directory (one subdirectory per skill,
// plus the README that documents the convention). pok adopt installs the
// skill subdirectories into a project's .agents/skills/.
func Skills() fs.FS {
	sub, err := fs.Sub(skills, "skills")
	if err != nil {
		panic(err)
	}
	return sub
}

// Workflows returns agent-home's shared workflows, one subdirectory each
// with a SKILL.md. pok adopt installs them next to the skills in
// .agents/skills/, so a project carries the procedures its AGENTS.md tells
// agents to follow.
func Workflows() fs.FS {
	sub, err := fs.Sub(workflows, "workflows")
	if err != nil {
		panic(err)
	}
	return sub
}
