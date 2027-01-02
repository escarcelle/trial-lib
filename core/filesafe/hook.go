package filesafe

import "go.escarcelle.dev/trial-lib/core/filesafe/internal/testhook"

func init() {
	testhook.SetWriteCause = func(v any, cause error) {
		if we, ok := v.(*WriteError); ok {
			we.cause = holdCause(cause)
		}
	}
}
