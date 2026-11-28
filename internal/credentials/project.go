package credentials

import (
	"context"
	"fmt"
)

// ProjectSecrets resolves `[sandbox.secrets]`: environment variable name
// to Source. They come from the same sources as a Harness's credential.
func ProjectSecrets(ctx context.Context, r Resolver, table map[string]any) (map[string]string, error) {
	out := make(map[string]string, len(table))
	for _, name := range sortedKeys(table) {
		src, ok := ParseSource(table[name])
		if !ok {
			return nil, fmt.Errorf("sandbox.secrets.%s: must say where the secret comes from, e.g. `{ stored = \"name\" }`", name)
		}
		v, err := r.Resolve(ctx, src)
		if err != nil {
			return nil, fmt.Errorf("sandbox.secrets.%s: %w", name, err)
		}
		out[name] = v
	}
	return out, nil
}
