package authorization

import (
	"fmt"
	"plugin"
)

func NewCustomClaimMapper(path string) (ClaimMapper, error) {
	// Load the plugin
	p, err := plugin.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open the custom claim mapper at %s: %w", path, err)
	}

	// Look up the required symbol "NewClaimMapper"
	symClaimMapper, err := p.Lookup("NewClaimMapper")
	if err != nil {
		return nil, fmt.Errorf("custom claim mapper at %s: does not export 'NewClaimMapper' function: %w", path, err)
	}

	// Assert that the symbol is of the correct type
	newClaimMapper, ok := symClaimMapper.(func() (ClaimMapper, error))
	if !ok {
		return nil, fmt.Errorf("custom claim mapper at %s: function NewClaimMapper does not adhere to interface func()(ClaimMapper, error)", path)
	}

	// Create an instance of the claim mapper
	claimMapper, err := newClaimMapper()
	if err != nil {
		return nil, fmt.Errorf("custom claim mapper at %s: failed to create custom claim mapper: %w", path, err)
	}

	return claimMapper, nil
}
