package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const sdkGroupPrefix = "sdk-"

type maintainerSection struct {
	comment string
	members []string
}

// writeDotProjectMaintainers renders a CNCF dot-project maintainers.yaml for the given org folder
func writeDotProjectMaintainers(orgDir, orgName, projectID, output string) error {
	cfg, err := unmarshal(filepath.Join(orgDir, "org.yaml"))
	if err != nil {
		return fmt.Errorf("error in %s: %v", orgDir, err)
	}

	var core []string
	core = append(core, cfg.Teams[TSC].Members...)
	core = append(core, cfg.Teams[GB].Members...)
	orgGroup, err := unmarshalGroup(filepath.Join(orgDir, "org", "workgroup.yaml"))
	if err != nil {
		return fmt.Errorf("error in org workgroup: %v", err)
	}
	core = append(core, orgGroup.Maintainers...)

	sections := []maintainerSection{{comment: "Technical Steering Committee, Governance Board and org maintainers", members: core}}

	entries, err := os.ReadDir(orgDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), sdkGroupPrefix) {
			continue
		}
		path := filepath.Join(orgDir, entry.Name(), "workgroup.yaml")
		group, err := unmarshalGroup(path)
		if err != nil {
			return fmt.Errorf("error in %s: %v", path, err)
		}
		sections = append(sections, maintainerSection{comment: entry.Name(), members: group.Maintainers})
	}

	if !slices.ContainsFunc(sections, func(s maintainerSection) bool {
		return slices.ContainsFunc(s.members, func(m string) bool { return m != "" })
	}) {
		return fmt.Errorf("no maintainers found in %s", orgDir)
	}

	return os.WriteFile(output, []byte(renderDotProjectMaintainers(orgName, projectID, sections)), 0644)
}

func renderDotProjectMaintainers(orgName, projectID string, sections []maintainerSection) string {
	var b strings.Builder
	b.WriteString("# Maintainer roster for OpenFeature\n")
	b.WriteString("# Documentation: https://github.com/cncf/automation/tree/main/utilities/dot-project\n")
	b.WriteString("# GENERATED from https://github.com/open-feature/community by community-tooling; do not edit by hand\n\n")
	b.WriteString("#  Maintainers: Please connect your GitHub handle to your LFID on openprofile.dev to enable automatic access to CNCF resources. The system will use your primary email address for setup.\n")
	b.WriteString("maintainers:\n")
	fmt.Fprintf(&b, "  - project_id: %q\n", projectID)
	fmt.Fprintf(&b, "    org: %q\n", orgName)
	b.WriteString("    teams:\n")
	b.WriteString("      - name: \"maintainers\"\n")
	b.WriteString("        members:\n")

	seen := map[string]bool{}
	for _, s := range sections {
		var fresh []string
		for _, m := range s.members {
			key := strings.ToLower(m)
			if m == "" || seen[key] {
				continue
			}
			seen[key] = true
			fresh = append(fresh, m)
		}
		if len(fresh) == 0 {
			fmt.Fprintf(&b, "          # %s: all maintainers already listed above\n", s.comment)
			continue
		}
		slices.SortFunc(fresh, func(a, c string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(c)) })
		fmt.Fprintf(&b, "          # %s\n", s.comment)
		for _, m := range fresh {
			fmt.Fprintf(&b, "          - %s\n", m)
		}
	}
	return b.String()
}
