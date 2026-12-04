package cli

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"toa/internal/notify"
)

// Links toa puts in its notifications: toaswitch://login/<profile> signs a
// profile in again, toaswitch://open shows the account menu.
const (
	linkLogin = "login"
	linkOpen  = "open"
)

func loginLink(name string) string {
	return notify.Scheme + "://" + linkLogin + "/" + url.PathEscape(name)
}

func openLink() string {
	return notify.Scheme + "://" + linkOpen
}

// cmdOpenURL handles a toaswitch: link, which Windows runs in a new console
// when a notification is clicked. Any web page can open such a link too, so
// only the links toa itself makes are accepted, a login only for a profile
// that is already saved, and the login is confirmed before it starts.
func (a *App) cmdOpenURL(ctx context.Context, args []string) error {
	link := strings.Join(args, " ")
	if len(args) != 1 {
		return errors.New(a.t(msgErrBadLink, link))
	}
	u, err := url.Parse(link)
	if err != nil || !strings.EqualFold(u.Scheme, notify.Scheme) {
		return errors.New(a.t(msgErrBadLink, link))
	}

	switch strings.ToLower(u.Host) {
	case linkOpen:
		return a.cmdMenu(ctx)
	case linkLogin:
		return a.signInAgain(ctx, strings.Trim(u.Path, "/"), link)
	}
	return errors.New(a.t(msgErrBadLink, link))
}

// signInAgain logs a saved profile in again, then goes back to the account
// that was in use, so the click does not switch accounts under the user.
func (a *App) signInAgain(ctx context.Context, name, link string) error {
	list, err := a.store.List()
	if err != nil {
		return err
	}
	email, found := "", false
	for i := range list {
		if list[i].Name == name {
			email, found = list[i].Account.Email, true
			break
		}
	}
	if !found {
		return errors.New(a.t(msgErrBadLink, link))
	}

	who := email
	if who == "" {
		who = name
	}
	if !a.confirmDefaultYes(a.t(msgSignInAgainPrompt, who)) {
		a.writeln(a.t(msgCanceled))
		return nil
	}

	previous, _ := a.store.FindByUUID(a.activeUUID())
	if err := a.cmdLogin(ctx, email); err != nil {
		return err
	}
	if previous != "" && previous != name {
		a.writeln()
		return a.cmdUse(ctx, previous)
	}
	return nil
}
