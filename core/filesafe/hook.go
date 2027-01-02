package filesafe

import "github.com/escarcelle/trial-lib/core/filesafe/internal/testhook"

func init() {
	testhook.SetWriteCause = func(v any, cause error) {
		if we, ok := v.(*WriteError); ok {
			we.cause = holdCause(cause)
		}
	}
}
