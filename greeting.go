// Package greeting is a throwaway library that tries the CI of escarcelle.
package greeting

// For returns a greeting for name, or for the world without one.
func For(name string) string {
	if name == "" {
		name = "world"
	}
	return "Hello, " + name + "!"
}

// Queued has the first text.
const Queued = "first"
