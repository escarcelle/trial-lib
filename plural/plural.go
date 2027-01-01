// Package plural is a second module with versions of its own.
package plural

// Of returns word in the plural unless n is 1.
func Of(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// Both names two of what.
func Both(what string) string { return "both " + what + "s" }

// All names every one of what.
func All(what string) string { return "all " + what + "s" }
