module go.escarcelle.dev/storewire

go 1.27.5

require (
	go.escarcelle.dev/core v1.0.0-dev.19
	go.escarcelle.dev/process v1.0.0-dev.7
	go.escarcelle.dev/sqlitestore v1.0.0-dev.38
	go.escarcelle.dev/web v1.0.0-dev.1
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.3.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	go.escarcelle.dev/outbound v1.0.0-dev.8 // indirect
	go.escarcelle.dev/textfold v1.0.0-dev.3 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.13.2 // indirect
	modernc.org/sqlite v1.64.0 // indirect
)

replace go.escarcelle.dev/apptest => ../apptest

replace go.escarcelle.dev/chartdata => ../chartdata

replace go.escarcelle.dev/chartdata/internal/gen => ../chartdata/internal/gen

replace go.escarcelle.dev/core => ../core

replace go.escarcelle.dev/core/secretscan/internal/gen => ../core/secretscan/internal/gen

replace go.escarcelle.dev/kirocli => ../kirocli

replace go.escarcelle.dev/outbound => ../outbound

replace go.escarcelle.dev/process => ../process

replace go.escarcelle.dev/sqlitestore => ../sqlitestore

replace go.escarcelle.dev/textfold => ../textfold

replace go.escarcelle.dev/toast => ../toast

replace go.escarcelle.dev/unpack => ../unpack

replace go.escarcelle.dev/web => ../web

replace go.escarcelle.dev/wiregen => ../wiregen

replace go.escarcelle.dev/yamlenv => ../yamlenv
