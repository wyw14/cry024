package domain

import "strings"

func IdempotencyScope(serviceDeskID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
