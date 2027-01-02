module go.escarcelle.dev/trial-lib/chartdata/internal/gen

go 1.27.5

require (
	go.escarcelle.dev/trial-lib/chartdata v1.0.0-dev.0
	go.escarcelle.dev/trial-lib/wiregen v1.0.0-dev.0
	golang.org/x/mod v0.44.0
)

require (
	go.escarcelle.dev/trial-lib/core v1.0.0-dev.0 // indirect
	go.escarcelle.dev/trial-lib/process/health v1.0.0-dev.0 // indirect
	go.escarcelle.dev/trial-lib/web/httpserver v1.0.0-dev.0 // indirect
	go.escarcelle.dev/trial-lib/web/httpwire v1.0.0-dev.0 // indirect
	go.escarcelle.dev/trial-lib/process/measure v1.0.0-dev.0 // indirect
	go.escarcelle.dev/trial-lib/outbound/proxyrule v1.0.0-dev.0 // indirect
	go.escarcelle.dev/trial-lib/web/sse v1.0.0-dev.0 // indirect
	go.escarcelle.dev/trial-lib/outbound/ssrf v1.0.0-dev.0 // indirect
	go.escarcelle.dev/trial-lib/textfold v1.0.0-dev.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace go.escarcelle.dev/trial-lib/chartdata => ../..

replace go.escarcelle.dev/trial-lib/wiregen => ../../../wiregen
