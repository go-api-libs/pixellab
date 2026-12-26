package pixellab

import (
	"iter"
	"net/url"
)

// exportOrder is the order PixelLab's own exports list the directions in: south first, then round through east, north
// and west.
var exportOrder = []Direction{
	DirectionSouth, DirectionSouthEast, DirectionEast, DirectionNorthEast,
	DirectionNorth, DirectionNorthWest, DirectionWest, DirectionSouthWest,
}

// All returns every URL there is, in the order PixelLab's own exports list them: south, south-east, east, north-east,
// north, north-west, west, south-west. A 4-directional character has 4, an 8-directional one 8, an object of one
// direction 1, and what is not made yet none.
func (u RotationURLs) All() iter.Seq2[Direction, url.URL] {
	return func(yield func(Direction, url.URL) bool) {
		for _, d := range exportOrder {
			if v, ok := u.Get(d); ok && !yield(d, v) {
				return
			}
		}
	}
}

// Length returns the number of rotation URLs present.
func (u RotationURLs) Length() int {
	n := 0
	for range u.All() {
		n++
	}

	return n
}

// IsEightDirectional reports whether diagonal rotations are present.
func (u RotationURLs) IsEightDirectional() bool {
	return u.NorthEast != (url.URL{}) ||
		u.SouthEast != (url.URL{}) ||
		u.SouthWest != (url.URL{}) ||
		u.NorthWest != (url.URL{})
}

// Get returns the URL for the given direction. The second return value is
// false if dir is DirectionNone, unknown, or unset (diagonals on a 4-dir set).
func (u RotationURLs) Get(dir Direction) (url.URL, bool) {
	var v url.URL

	switch dir {
	case DirectionNorth:
		v = u.North
	case DirectionNorthEast:
		v = u.NorthEast
	case DirectionEast:
		v = u.East
	case DirectionSouthEast:
		v = u.SouthEast
	case DirectionSouth:
		v = u.South
	case DirectionSouthWest:
		v = u.SouthWest
	case DirectionWest:
		v = u.West
	case DirectionNorthWest:
		v = u.NorthWest
	default: // none, or one PixelLab does not have
	}

	return v, v != (url.URL{})
}

// Keys returns just the directions, in the order of All.
func (u RotationURLs) Keys() iter.Seq[Direction] {
	return func(yield func(Direction) bool) {
		for d := range u.All() {
			if !yield(d) {
				return
			}
		}
	}
}

// Values returns just the URLs, in the order of All.
func (u RotationURLs) Values() iter.Seq[url.URL] {
	return func(yield func(url.URL) bool) {
		for _, v := range u.All() {
			if !yield(v) {
				return
			}
		}
	}
}
