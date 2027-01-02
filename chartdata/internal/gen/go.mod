module github.com/escarcelle/trial-lib/chartdata/internal/gen

go 1.27.5

require (
	github.com/escarcelle/trial-lib/chartdata v0.0.0-20270102192617-1b1a05e9d96e
	github.com/escarcelle/trial-lib/wiregen v0.0.0-20270102192715-1ca1e80224c3
	golang.org/x/mod v0.44.0
)

require (
	github.com/escarcelle/trial-lib/core v0.0.0-20270102192453-0f7a21854161 // indirect
	github.com/escarcelle/trial-lib/outbound v0.0.0-20270102192528-06616e137708 // indirect
	github.com/escarcelle/trial-lib/process v0.0.0-20270102192528-06616e137708 // indirect
	github.com/escarcelle/trial-lib/textfold v0.0.0-20270102192453-0f7a21854161 // indirect
	github.com/escarcelle/trial-lib/web v0.0.0-20270102192617-1b1a05e9d96e // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace github.com/escarcelle/trial-lib/chartdata => ../..

replace github.com/escarcelle/trial-lib/wiregen => ../../../wiregen
