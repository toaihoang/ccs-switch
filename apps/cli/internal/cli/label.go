package cli

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxLabelRunes = 48
	clearLabelArg = "--clear"
)

// cmdLabel shows, sets or clears (with --clear) the label of a profile. Claude
// cannot tell a company's Pro or Max seat from a private one, so the label is
// how the user marks which account is which.
func (a *App) cmdLabel(input, label string, given bool) error {
	name, err := a.store.Resolve(input)
	if err != nil {
		return err
	}

	if !given {
		if current := a.store.Label(name); current != "" {
			a.writeln(a.t(msgLabelShow, name, current))
		} else {
			a.writeln(a.t(msgLabelNone, name, name))
		}
		return nil
	}

	if label == clearLabelArg || label == "-" {
		if err := a.store.SetLabel(name, ""); err != nil {
			return err
		}
		a.writeln(a.t(msgLabelCleared, name))
		return nil
	}

	label, ok := cleanLabel(label)
	if !ok {
		return errors.New(a.t(msgErrInvalidLabel, maxLabelRunes))
	}
	if err := a.store.SetLabel(name, label); err != nil {
		return err
	}
	a.writeln(a.t(msgLabelSet, name, label))
	return nil
}

// cleanLabel collapses spaces and rejects control characters, which could
// break the card layout or smuggle terminal escape codes into the status line.
func cleanLabel(s string) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || utf8.RuneCountInString(s) > maxLabelRunes {
		return "", false
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return "", false
		}
	}
	return s, true
}

func (a *App) cmdRename(input, newName string) error {
	oldName, err := a.store.Resolve(input)
	if err != nil {
		return err
	}
	if err := a.checkProfileName(newName); err != nil {
		return err
	}
	if oldName == newName {
		a.writeln(a.t(msgRenameSame, oldName))
		return nil
	}

	if err := a.store.Rename(oldName, newName); err != nil {
		return err
	}
	a.writeln(a.t(msgRenamed, oldName, newName, newName))
	return nil
}
