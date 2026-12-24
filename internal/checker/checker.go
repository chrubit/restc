// SPDX-License-Identifier: GPL-3.0-or-later

// Package checker validates a set of parsed .rsl files as one program, and builds the model
// of a program that has no errors.
//
// Most rules stay silent when something they depend on could not be read, because that cause
// is already reported.
package checker

import (
	"context"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
	"github.com/chrubit/restc/internal/validation"
	"github.com/chrubit/restc/model"
)

// Checker checks one program at a time. It can be reused, but not by several goroutines.
type Checker struct {
	fileSet *token.FileSet

	// program is the input grouped by kind, with what the checks learn about it.
	program *program

	// symbols finds a declaration or built-in by name.
	symbols *symbolTable

	// validations is only set once CheckProperties has started.
	validations *validation.Registry
	diagnostics Diagnostics

	// model stays nil when the program has errors.
	model *model.Model
}

// New returns a Checker ready for Check.
func New() *Checker {
	return &Checker{}
}

// Check checks the files as one program. It runs all five checks even when an early one
// fails, so a single run reports every independent error. The returned error is only for a
// cancelled context; problems in the source are in Diagnostics.
func (c *Checker) Check(ctx context.Context, fileSet *token.FileSet, files []*ast.File) error {
	c.reset(fileSet, files)
	if err := c.CheckDeclarations(ctx); err != nil {
		return err
	}
	if err := c.CheckReferences(ctx); err != nil {
		return err
	}
	if err := c.CheckProperties(ctx); err != nil {
		return err
	}
	if err := c.CheckSecurity(ctx); err != nil {
		return err
	}
	if err := c.CheckEndpoints(ctx); err != nil {
		return err
	}
	c.checkUnusedDeclarations()
	if !c.HasErrors() {
		c.model = c.buildModel()
	}
	return nil
}

// Diagnostics returns the errors and warnings, sorted by file, line and column, without
// repeats.
func (c *Checker) Diagnostics() Diagnostics {
	return sortedUnique(c.diagnostics)
}

// HasErrors reports whether the program was rejected. Warnings alone do not count.
func (c *Checker) HasErrors() bool {
	return c.Diagnostics().HasErrors()
}

// Model returns the checked program, or nil when there are errors.
func (c *Checker) Model() *model.Model {
	return c.model
}

// reset drops everything from an earlier run and indexes the files.
func (c *Checker) reset(fileSet *token.FileSet, files []*ast.File) {
	c.fileSet = fileSet
	c.diagnostics = nil
	c.model = nil
	c.program = newProgram(files)
	c.symbols = newSymbolTable(c.program.declarations)
}
