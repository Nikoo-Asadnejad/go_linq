import (
      "sort"
      "golang.org/x/exp/constraints"
  )


package internals

// Distinct returns all unique elements from 'items'.
func Distinct[T comparable](items []T) []T {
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

// Where filters items by the given predicate.
func Where[T any](items []T, predicate func(T) bool) []T {
	var result []T
	for _, v := range items {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// MapSlice transforms each item using 'selector'.
func MapSlice[T any, R any](items []T, selector func(T) R) []R {
	result := make([]R, len(items))
	for i, v := range items {
		result[i] = selector(v)
	}
	return result
}

// Any returns true if any item satisfies the predicate.
func Any[T any](items []T, predicate func(T) bool) bool {
	for _, v := range items {
		if predicate(v) {
			return true
		}
	}
	return false
}

// All returns true if every item satisfies the predicate.
func All[T any](items []T, predicate func(T) bool) bool {
	for _, v := range items {
		if !predicate(v) {
			return false
		}
	}
	return true
}

// Count returns the number of elements matching the predicate.
func Count[T any](items []T, predicate func(T) bool) int {
	count := 0
	for _, v := range items {
		if predicate(v) {
			count++
		}
	}
	return count
}

// First returns the first element matching the predicate or nil.
func First[T any](items []T, predicate func(T) bool) (T, bool) {
	for _, v := range items {
		if predicate(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// Last returns the last element matching the predicate or nil.
func Last[T any](items []T, predicate func(T) bool) (T, bool) {
	for i := len(items) - 1; i >= 0; i-- {
		if predicate(items[i]) {
			return items[i], true
		}
	}
	var zero T
	return zero, false
}

// Take returns the first n items.
func Take[T any](items []T, n int) []T {
	if n > len(items) {
		n = len(items)
	}
	result := make([]T, n)
	copy(result, items[:n])
	return result
}

// Skip skips the first n items and returns the rest.
func Skip[T any](items []T, n int) []T {
	if n >= len(items) {
		return []T{}
	}
	return items[n:]
}

// SelectMany flattens a slice of slices.
func SelectMany[T any, R any](items []T, selector func(T) []R) []R {
	var result []R
	for _, v := range items {
		result = append(result, selector(v)...)
	}
	return result
}

// Aggregate reduces a slice into a single value.
func Aggregate[T any, R any](items []T, seed R, aggregator func(R, T) R) R {
	acc := seed
	for _, v := range items {
		acc = aggregator(acc, v)
	}
	return acc
}

// Sum sums a slice of numbers using generics.
func Sum[T interface{ int | int64 | float64 }](items []T) T {
	var total T
	for _, v := range items {
		total += v
	}
	return total
}

// GroupBy groups elements by a key selector.
func GroupBy[T any, K comparable](items []T, keySelector func(T) K) map[K][]T {
	result := make(map[K][]T)
	for _, v := range items {
		key := keySelector(v)
		result[key] = append(result[key], v)
	}
	return result
}

// OrderBy sorts a slice ascending by key.
func OrderBy[T any, K constraints.Ordered](items []T, keySelector func(T) K) []T {
	result := make([]T, len(items))
	copy(result, items)
	sort.Slice(result, func(i, j int) bool {
		return keySelector(result[i]) < keySelector(result[j])
	})
	return result
}

// OrderByDescending sorts a slice descending by key.
func OrderByDescending[T any, K constraints.Ordered](items []T, keySelector func(T) K) []T {
	result := make([]T, len(items))
	copy(result, items)
	sort.Slice(result, func(i, j int) bool {
		return keySelector(result[i]) > keySelector(result[j])
	})
	return result
}
