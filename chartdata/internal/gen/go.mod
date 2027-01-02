module github.com/escarcelle/trial-lib/chartdata/internal/gen

go 1.27.5

require (
	github.com/escarcelle/trial-lib/chartdata v0.0.0-20270102202437-795e30cd7022
	github.com/escarcelle/trial-lib/wiregen v0.0.0-20270102202608-9fef342e3828
	golang.org/x/mod v0.44.0
)

require (
	github.com/escarcelle/trial-lib/core v0.0.0-20270102202216-d007f51d5af9 // indirect
	github.com/escarcelle/trial-lib/outbound v0.0.0-20270102202321-f37e3c47e867 // indirect
	github.com/escarcelle/trial-lib/process v0.0.0-20270102202321-f37e3c47e867 // indirect
	github.com/escarcelle/trial-lib/textfold v0.0.0-20270102202216-d007f51d5af9 // indirect
	github.com/escarcelle/trial-lib/web v0.0.0-20270102202437-795e30cd7022 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace github.com/escarcelle/trial-lib/chartdata => ../..

replace github.com/escarcelle/trial-lib/wiregen => ../../../wiregen
