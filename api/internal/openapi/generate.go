// Package openapi holds the code generated from openapi/openapi.yaml.
//
// The models live in this package, and each OpenAPI tag gets its own subpackage
// with a strict server interface. Never edit the generated files (*.gen.go).
//
// Run `go generate ./internal/openapi` after changing the spec. Bundling needs Node.js (npx).
package openapi

// 1. Bundle the split spec into one file, because oapi-codegen cannot follow refs across files.
//go:generate npx -y @redocly/cli@2.97.0 bundle ../../../openapi/openapi.yaml -o openapi.bundle.yaml
// 2. Fold the schema aliases created by bundling.
//go:generate go run ../../tools/normalize-openapi openapi.bundle.yaml
// 3. Generate the models, then a server per tag.
//go:generate go tool oapi-codegen -config config/models.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/cardbook.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/file.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/financialasset.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/notification.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/qualification.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/resource.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/salary.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/setting.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/share.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/sharedlink.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/user.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/vocabulary.yaml openapi.bundle.yaml
//go:generate go tool oapi-codegen -config config/weight.yaml openapi.bundle.yaml
