package greeting

import "github.com/escarcelle/trial-lib/plural"

// FarewellAll says goodbye to every one of what.
func FarewellAll(what string) string { return Farewell(plural.All(what)) }
