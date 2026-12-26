package maven

import (
	"cmp"
	"slices"
	"unicode/utf16"
)

// Maven keeps some of its working sets in Java hash sets and walks them in the order of the hash
// table. Where artifacts need each other in a circle, that order decides which one is settled
// first, and so which version wins. hashSet walks in the same order, so that the same one wins.

// hashSet holds items with the hash that Java gives them.
type hashSet[T comparable] struct {
	items  []T // in the order in which they were added
	hashes []int32
	held   map[T]bool
}

// add reports whether the item is new.
func (s *hashSet[T]) add(item T, hash int32) bool {
	if s.held[item] {
		return false
	}
	if s.held == nil {
		s.held = map[T]bool{}
	}
	s.held[item] = true
	s.items, s.hashes = append(s.items, item), append(s.hashes, hash)
	return true
}

func (s *hashSet[T]) holdsAll(other *hashSet[T]) bool {
	return !slices.ContainsFunc(other.items, func(item T) bool { return !s.held[item] })
}

// ordered returns the items as Java's HashSet iterates over them: by their place in the table, and
// in one place by the order in which they were added.
func (s *hashSet[T]) ordered() []T {
	size := tableSize(s.hashes)
	places := make([]int, len(s.items))
	for i := range places {
		places[i] = i
	}
	slices.SortStableFunc(places, func(a, b int) int {
		return cmp.Compare(tablePlace(s.hashes[a], size), tablePlace(s.hashes[b], size))
	})
	result := make([]T, len(places))
	for i, place := range places {
		result[i] = s.items[place]
	}
	return result
}

// tablePlace is the place of a hash in a table of a size that is a power of two.
func tablePlace(hash int32, size int) int {
	bits := uint32(hash)
	return int((bits ^ bits>>16) & uint32(size-1))
}

// tableSize follows the growth of Java's table: it starts with 16 places and doubles when it is
// three quarters full, or when a ninth item meets one place of a table of fewer than 64. Java
// turns such a place of a larger table into a tree, with another order. That needs nine items
// whose hashes agree in the last six bits, which the numbers and names here do not give.
func tableSize(hashes []int32) int {
	size := 16
	for count := 1; count <= len(hashes); count++ {
		if size < 64 && sharingPlace(hashes[:count], size) > 8 {
			size *= 2
		}
		if count > size*3/4 {
			size *= 2
		}
	}
	return size
}

// sharingPlace counts the hashes that share the place of the last one.
func sharingPlace(hashes []int32, size int) int {
	last, count := tablePlace(hashes[len(hashes)-1], size), 0
	for _, hash := range hashes {
		if tablePlace(hash, size) == last {
			count++
		}
	}
	return count
}

// javaStringHash is String.hashCode of Java.
func javaStringHash(text string) int32 {
	var hash int32
	for _, unit := range utf16.Encode([]rune(text)) {
		hash = 31*hash + int32(unit)
	}
	return hash
}
