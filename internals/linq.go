package internals

func distinct[T comparable](items []T) []T {
	set := make(map[T]struct{})
	var result []T
	for _, v := range items {
		if _, exists := set[v]; !exists {
			set[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

func where[T any](items []T, predicate func(T) bool) []T {
	var result []T
	for _, v := range items {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

func mapSlice[T any, R any](items []T, selector func(T) R) []R {
	result := make([]R, len(items))
	for i, v := range items {
		result[i] = selector(v)
	}
	return result
}

func any[T any](items []T, predicate func(T) bool) bool {
	for _, v := range items {
		if predicate(v) {
			return true
		}
	}
	return false
}

func all[T any](items []T, predicate func(T) bool) bool {
	for _, v := range items {
		if !predicate(v) {
			return false
		}
	}
	return true
}
