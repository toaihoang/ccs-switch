//go:build !windows && !linux && !darwin

package term

import "os"

func isTerminal(*os.File) bool { return false }

func makeRaw(*os.File) (func() error, error) { return nil, ErrUnsupported }

func width(*os.File) int { return 0 }
