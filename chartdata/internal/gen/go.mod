module github.com/escarcelle/trial-lib/chartdata/internal/gen

go 1.27.5

require (
	github.com/escarcelle/trial-lib/chartdata v1.0.0-dev.0
	github.com/escarcelle/trial-lib/wiregen v1.0.0-dev.0
	golang.org/x/mod v0.44.0
)

require (
	github.com/escarcelle/trial-lib/core v1.0.0-dev.0 // indirect
	github.com/escarcelle/trial-lib/process/health v1.0.0-dev.0 // indirect
	github.com/escarcelle/trial-lib/web/httpserver v1.0.0-dev.0 // indirect
	github.com/escarcelle/trial-lib/web/httpwire v1.0.0-dev.0 // indirect
	github.com/escarcelle/trial-lib/process/measure v1.0.0-dev.0 // indirect
	github.com/escarcelle/trial-lib/outbound/proxyrule v1.0.0-dev.0 // indirect
	github.com/escarcelle/trial-lib/web/sse v1.0.0-dev.0 // indirect
	github.com/escarcelle/trial-lib/outbound/ssrf v1.0.0-dev.0 // indirect
	github.com/escarcelle/trial-lib/textfold v1.0.0-dev.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace github.com/escarcelle/trial-lib/chartdata => ../..

replace github.com/escarcelle/trial-lib/wiregen => ../../../wiregen
