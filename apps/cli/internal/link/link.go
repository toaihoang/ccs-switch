// Package link makes a folder appear inside another one: a directory junction
// on Windows, which needs no administrator rights or Developer Mode unlike a
// symbolic link, and a symbolic link elsewhere.
package link

// Pair asks for a link at Link that shows the folder Target.
type Pair struct {
	Link, Target string
}

// Dirs creates the links. Link must not exist yet.
func Dirs(pairs []Pair) error {
	if len(pairs) == 0 {
		return nil
	}
	return dirs(pairs)
}
