// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import "fmt"

// describe names a block in a message, such as endpoint "Archive".
func describe(kind, name string) string {
	return fmt.Sprintf("%s %q", kind, name)
}
