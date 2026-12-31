module go.escarcelle.dev/apptest

go 1.27.5

require (
	github.com/VictoriaMetrics/metricsql v0.87.6
	go.escarcelle.dev/core v1.0.0-dev.19
	go.escarcelle.dev/process v1.0.0-dev.7
	go.yaml.in/yaml/v4 v4.0.0
)

require (
	github.com/VictoriaMetrics/metrics v1.45.1 // indirect
	github.com/valyala/fastrand v1.1.0 // indirect
	github.com/valyala/histogram v1.2.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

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

replace go.escarcelle.dev/web => ../web

replace go.escarcelle.dev/wiregen => ../wiregen

replace go.escarcelle.dev/yamlenv => ../yamlenv
