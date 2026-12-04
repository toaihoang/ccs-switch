//go:build !windows

package link

import "os"

func dirs(pairs []Pair) error {
	for _, p := range pairs {
		if err := os.Symlink(p.Target, p.Link); err != nil {
			return err
		}
	}
	return nil
}
