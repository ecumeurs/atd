package exploration

import (
	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/links"
	"atd-tools/pkg/workspace"
)

// @spec-link [[mechanic_atd_exploration_graph]]
// Explorer manages the ATD dependency graph and source code links with in-memory caching.
type Explorer struct {
	ProjectRoot string
	DocsDir     string
	Graph       *DependencyGraph
	SpecLinks   []SpecLink
	TestLinks   []TestLink
	Config      *config.Config
	// Unresolved holds the tags that name no known atom.
	Unresolved []links.Tag
	// Unchecked holds the tags that name an atom of a project that can't be
	// looked in.
	Unchecked []UncheckedTag
	// Scans holds the scan of every file that carries at least one tag,
	// keyed by project-relative path.
	Scans map[string]*links.FileScan

	project *workspace.Project
	// refs says what a reference means. It is there once the atoms are read.
	refs *workspace.References
	// others holds the atoms of other projects looked up so far. They are no
	// part of the graph.
	others map[workspace.Atom]*atom.AtomData
	// err is why the project could not be read.
	err error
}

// UncheckedTag is a tag whose atom was not looked for, and why.
type UncheckedTag struct {
	links.Tag
	Why string
}

type DependencyGraph struct {
	Atoms map[string]*atom.AtomData `json:"atoms"`
}

type SpecLink struct {
	AtomID   string `json:"atom_id"`
	FilePath string `json:"file_path"`
	Line     int    `json:"line"`
	// Tag carries the declaration the tag sits on (scope, name, lines).
	Tag links.Tag `json:"tag"`
	// InTest and E2E describe the file the tag is in.
	InTest bool `json:"in_test,omitempty"`
	E2E    bool `json:"e2e,omitempty"`
}

type TestLink struct {
	AtomID   string    `json:"atom_id"`
	TestFile string    `json:"test_file"`
	Line     int       `json:"line"`
	Tag      links.Tag `json:"tag"`
	E2E      bool      `json:"e2e,omitempty"`
}

// @spec-link [[atd_health_snapshot_schema]]
type TraceSnapshot struct {
	TargetID      string               `json:"target_id"`
	Layer         string               `json:"layer"`
	HealthSummary HealthSummary        `json:"health_summary"`
	Metrics       TraceMetrics         `json:"metrics"`
	GraphSlice    TraceGraphSlice      `json:"graph_slice"`
	Context       map[string]AtomBrief `json:"context"`
	Warnings      []string             `json:"warnings"`
}

type AtomBrief struct {
	ID        string `json:"id"`
	HumanName string `json:"human_name"`
	Type      string `json:"type"`
	Layer     string `json:"layer"`
	Intent    string `json:"intent"`
	Logic     string `json:"logic"`
	FilePath  string `json:"file_path"`
}

type HealthSummary struct {
	AncestryComplete   bool    `json:"ancestry_complete"`
	HasBusinessOrigin  bool    `json:"has_business_origin"`
	ImplementationRate float64 `json:"implementation_rate"`
	TestCoverageRate   float64 `json:"test_coverage_rate"`
}

type TraceMetrics struct {
	TotalDependents       int `json:"total_dependents"`
	ImplementedDependents int `json:"implemented_dependents"`
	TotalCodeFiles        int `json:"total_code_files"`
	TotalTests            int `json:"total_tests"`
}

type TraceGraphSlice struct {
	Parents    []string `json:"parents"`
	Dependents []string `json:"dependents"`
	CodeLinks  []string `json:"code_links"`
	TestLinks  []string `json:"test_links"`
}