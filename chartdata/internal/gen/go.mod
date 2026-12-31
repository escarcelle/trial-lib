module go.escarcelle.dev/chartdata/internal/gen

go 1.27.5

require (
	go.escarcelle.dev/chartdata v1.0.0-dev.15
	go.escarcelle.dev/wiregen v1.0.0-dev.8
	golang.org/x/mod v0.44.0
)

require (
	go.escarcelle.dev/core v1.0.0-dev.19 // indirect
	go.escarcelle.dev/outbound v1.0.0-dev.8 // indirect
	go.escarcelle.dev/process v1.0.0-dev.7 // indirect
	go.escarcelle.dev/textfold v1.0.0-dev.3 // indirect
	go.escarcelle.dev/web v1.0.0-dev.1 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace go.escarcelle.dev/chartdata => ../..

replace go.escarcelle.dev/wiregen => ../../../wiregen

replace go.escarcelle.dev/apptest => ../../../apptest

replace go.escarcelle.dev/core => ../../../core

replace go.escarcelle.dev/core/secretscan/internal/gen => ../../../core/secretscan/internal/gen

replace go.escarcelle.dev/kirocli => ../../../kirocli

replace go.escarcelle.dev/outbound => ../../../outbound

replace go.escarcelle.dev/process => ../../../process

replace go.escarcelle.dev/sqlitestore => ../../../sqlitestore

replace go.escarcelle.dev/storewire => ../../../storewire

replace go.escarcelle.dev/textfold => ../../../textfold

replace go.escarcelle.dev/toast => ../../../toast

replace go.escarcelle.dev/unpack => ../../../unpack

replace go.escarcelle.dev/web => ../../../web

replace go.escarcelle.dev/yamlenv => ../../../yamlenv
