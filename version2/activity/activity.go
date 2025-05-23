package activity

import "context"

// GetGreetingPrefix returns a custom greeting prefix
func GetGreetingPrefix(ctx context.Context) (string, error) {
	// In a real application, this could fetch from a database or external service
	return "Hey", nil
}
