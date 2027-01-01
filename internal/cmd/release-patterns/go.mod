module github.com/cplieger/releasename/internal/cmd/release-patterns

go 1.27.5

require (
	github.com/cplieger/forgeapi/v3 v3.0.0-dev.135
	github.com/cplieger/go/core v1.0.0-dev.19
	github.com/cplieger/releasename v1.0.0
)

require (
	github.com/cplieger/go/httpcache/v2 v2.0.0-dev.3 // indirect
	github.com/cplieger/go/httpclient/v2 v2.0.0-dev.56 // indirect
	github.com/cplieger/go/keyenc v1.4.0-dev.4 // indirect
	github.com/cplieger/go/proxyrule v1.0.0-dev.5 // indirect
	github.com/cplieger/go/ssrf/v2 v2.0.0-dev.31 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace github.com/cplieger/releasename => ../../..
