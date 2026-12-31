module go.escarcelle.dev/web

go 1.27.5

require (
	go.escarcelle.dev/core v1.0.0-dev.19
	go.escarcelle.dev/outbound v1.0.0-dev.8
	go.escarcelle.dev/process v1.0.0-dev.7
	go.escarcelle.dev/textfold v1.0.0-dev.3
	golang.org/x/net v0.65.0
	golang.org/x/sync v0.25.0
	pgregory.net/rapid v1.3.0
)

require golang.org/x/text v0.45.0 // indirect

replace go.escarcelle.dev/apptest => ../apptest

replace go.escarcelle.dev/chartdata => ../chartdata

replace go.escarcelle.dev/chartdata/internal/gen => ../chartdata/internal/gen

replace go.escarcelle.dev/core => ../core

replace go.escarcelle.dev/core/secretscan/internal/gen => ../core/secretscan/internal/gen

replace go.escarcelle.dev/kirocli => ../kirocli

replace go.escarcelle.dev/outbound => ../outbound

replace go.escarcelle.dev/process => ../process

replace go.escarcelle.dev/sqlitestore => ../sqlitestore

replace go.escarcelle.dev/storewire => ../storewire

replace go.escarcelle.dev/textfold => ../textfold

replace go.escarcelle.dev/toast => ../toast

replace go.escarcelle.dev/unpack => ../unpack

replace go.escarcelle.dev/wiregen => ../wiregen

replace go.escarcelle.dev/yamlenv => ../yamlenv
