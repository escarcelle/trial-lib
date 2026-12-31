module go.escarcelle.dev/unpack

go 1.27.5

require (
	github.com/nwaples/rardecode/v2 v2.4.7
	github.com/ulikunitz/xz v0.5.18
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

replace go.escarcelle.dev/storewire => ../storewire

replace go.escarcelle.dev/textfold => ../textfold

replace go.escarcelle.dev/toast => ../toast

replace go.escarcelle.dev/web => ../web

replace go.escarcelle.dev/wiregen => ../wiregen

replace go.escarcelle.dev/yamlenv => ../yamlenv
