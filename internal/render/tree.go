// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"fmt"
	"io"

	"github.com/chrubit/restc/internal/inspector"
)

// The connectors of a tree.
const (
	middleBranch = "├── "
	lastBranch   = "└── "
	middleIndent = "│   "
	lastIndent   = "    "
)

// Tree draws the namespace, the endpoints of a node before the segments below it.
func Tree(output io.Writer, root *inspector.Node) error {
	if _, err := fmt.Fprintln(output, nodeText(root)); err != nil {
		return err
	}
	return writeBranches(output, "", root)
}

func writeBranches(output io.Writer, prefix string, node *inspector.Node) error {
	total := len(node.Endpoints) + len(node.Children)
	for position, leaf := range node.Endpoints {
		branch, _ := connectors(position, total)
		if _, err := fmt.Fprintf(output, "%s%s%s %s\n", prefix, branch, leaf.Method, leaf.Name); err != nil {
			return err
		}
	}
	for position, child := range node.Children {
		branch, indent := connectors(len(node.Endpoints)+position, total)
		if _, err := fmt.Fprintln(output, prefix+branch+nodeText(child)); err != nil {
			return err
		}
		if err := writeBranches(output, prefix+indent, child); err != nil {
			return err
		}
	}
	return nil
}

// connectors returns what leads to an entry and what continues below it.
func connectors(position, total int) (string, string) {
	if position == total-1 {
		return lastBranch, lastIndent
	}
	return middleBranch, middleIndent
}

func nodeText(node *inspector.Node) string {
	if node.Resource == "" {
		return node.Segment
	}
	return node.Segment + "   [" + node.Resource + "]"
}
