// Command normalize-openapi rewrites a spec bundled by `redocly bundle` so that oapi-codegen can read it.
//
// The source spec registers each schema file under a PascalCase name in openapi.yaml
// (e.g. `Salary: {$ref: schemas/salary/salary.yaml}`), while schema files also reference
// each other by relative path. When bundling, Redocly names the inlined schema after its
// file (`salary`) and leaves the registered name as an alias (`Salary: {$ref: #/components/schemas/salary}`).
// oapi-codegen turns both into the same Go type name and fails.
//
// This command folds every alias into its target so that only the registered name remains,
// and capitalizes the remaining file-derived names (e.g. `errorDetail` to `ErrorDetail`).
//
// Usage: go run ./tools/normalize-openapi <bundled.yaml>
package main

import (
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

const schemaRefPrefix = "#/components/schemas/"

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: normalize-openapi <bundled.yaml>")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "normalize-openapi:", err)
		os.Exit(1)
	}
}

func run(path string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var doc map[string]any
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return err
	}

	components, ok := doc["components"].(map[string]any)
	if !ok {
		return fmt.Errorf("components not found")
	}
	schemas, ok := components["schemas"].(map[string]any)
	if !ok {
		return fmt.Errorf("components.schemas not found")
	}

	renames, err := normalizeSchemas(schemas)
	if err != nil {
		return err
	}
	rewriteRefs(doc, renames)

	out, err := yaml.Marshal(doc)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

// normalizeSchemas folds aliases into their targets and returns the old-to-new name mapping.
func normalizeSchemas(schemas map[string]any) (map[string]string, error) {
	renames := map[string]string{}

	// Fold `Alias: {$ref: #/components/schemas/target}` into `Alias: <target body>`.
	for name, body := range schemas {
		target, ok := aliasTarget(body)
		if !ok {
			continue
		}
		if prev, dup := renames[target]; dup {
			return nil, fmt.Errorf("schema %q is aliased by both %q and %q", target, prev, name)
		}
		renames[target] = name
	}
	for target, name := range renames {
		body, ok := schemas[target]
		if !ok {
			return nil, fmt.Errorf("alias %q points to missing schema %q", name, target)
		}
		schemas[name] = body
		delete(schemas, target)
	}

	// Capitalize schemas that were never registered in openapi.yaml.
	for name := range schemas {
		upper := capitalize(name)
		if upper == name {
			continue
		}
		if _, exists := schemas[upper]; exists {
			return nil, fmt.Errorf("cannot rename %q: %q already exists", name, upper)
		}
		schemas[upper] = schemas[name]
		delete(schemas, name)
		renames[name] = upper
	}
	return renames, nil
}

func aliasTarget(body any) (string, bool) {
	m, ok := body.(map[string]any)
	if !ok || len(m) != 1 {
		return "", false
	}
	ref, ok := m["$ref"].(string)
	if !ok || !strings.HasPrefix(ref, schemaRefPrefix) {
		return "", false
	}
	return strings.TrimPrefix(ref, schemaRefPrefix), true
}

// rewriteRefs replaces every schema $ref in the document according to renames.
func rewriteRefs(node any, renames map[string]string) {
	switch v := node.(type) {
	case map[string]any:
		for key, child := range v {
			if ref, ok := child.(string); key == "$ref" && ok && strings.HasPrefix(ref, schemaRefPrefix) {
				if renamed, ok := renames[strings.TrimPrefix(ref, schemaRefPrefix)]; ok {
					v[key] = schemaRefPrefix + renamed
				}
				continue
			}
			rewriteRefs(child, renames)
		}
	case []any:
		for _, child := range v {
			rewriteRefs(child, renames)
		}
	}
}

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
