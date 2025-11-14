package authorization

import (
	"fmt"
	"plugin"
)

func NewCustomAuthorizer(path string) (Authorizer, error) {
	// Load the plugin
	p, err := plugin.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load custom authorizer at %s: %w", path, err)
	}

	// Look up the required symbol "NewAuthorizer"
	symAuthorizer, err := p.Lookup("NewAuthorizer")
	if err != nil {
		return nil, fmt.Errorf("custom authorizer at %s: does not export 'NewAuthorizer' function: %w", path, err)
	}

	// Assert that the symbol is of the correct type
	newAuthorizer, ok := symAuthorizer.(func() (Authorizer, error))
	if !ok {
		return nil, fmt.Errorf("custom authorizer at %s: function NewAuthorizer does not match func()(Authorizer, error)", path)
	}

	// Create an instance of the authorizer
	authorizer, err := newAuthorizer()
	if err != nil {
		return nil, fmt.Errorf("plugin %s: failed to create authorizer: %w", path, err)
	}

	return authorizer, nil
}
