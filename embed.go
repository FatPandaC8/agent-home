// Package agenthome holds the resources that ship inside the pok binary, so
// a project can adopt the template without cloning agent-home.
package agenthome

import (
	"embed"
	"io/fs"
)

//go:embed templates/engineering
var templates embed.FS

//go:embed skills
var skills embed.FS

// EngineeringTemplate returns the engineering template rooted at its own
// directory: paths look like "AGENTS.md" and "project-knowledge/overview.md".
func EngineeringTemplate() fs.FS {
	sub, err := fs.Sub(templates, "templates/engineering")
	if err != nil {
		panic(err) // the path is a compile-time constant checked by go:embed
	}
	return sub
}

// Skills returns agent-home's skills directory (one subdirectory per skill,
// plus the README that documents the convention). pok adopt installs the
// skill subdirectories into a project's skills/.
func Skills() fs.FS {
	sub, err := fs.Sub(skills, "skills")
	if err != nil {
		panic(err)
	}
	return sub
}
