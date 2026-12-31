module go.escarcelle.dev/process

go 1.27.5

require (
	go.escarcelle.dev/core v1.0.0-dev.19
	pgregory.net/rapid v1.3.0
)

replace go.escarcelle.dev/apptest => ../apptest

replace go.escarcelle.dev/chartdata => ../chartdata

replace go.escarcelle.dev/chartdata/internal/gen => ../chartdata/internal/gen

replace go.escarcelle.dev/core => ../core

replace go.escarcelle.dev/core/secretscan/internal/gen => ../core/secretscan/internal/gen

replace go.escarcelle.dev/kirocli => ../kirocli

replace go.escarcelle.dev/outbound => ../outbound

replace go.escarcelle.dev/sqlitestore => ../sqlitestore

replace go.escarcelle.dev/storewire => ../storewire

replace go.escarcelle.dev/textfold => ../textfold

replace go.escarcelle.dev/toast => ../toast

replace go.escarcelle.dev/unpack => ../unpack

replace go.escarcelle.dev/web => ../web

replace go.escarcelle.dev/wiregen => ../wiregen

replace go.escarcelle.dev/yamlenv => ../yamlenv
