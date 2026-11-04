package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"

	"claude-switch/internal/claude"
	"claude-switch/internal/profile"
)

func (a *App) cmdUse(ctx context.Context, input string) error {
	name, err := a.store.Resolve(input)
	if err != nil {
		return err
	}

	target, err := a.store.Load(name)
	if err != nil {
		return err
	}
	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}

	alreadyActive, err := a.syncLiveBack(name)
	if err != nil {
		return err
	}
	if alreadyActive {
		a.writef("Đang dùng %q (%s) rồi\n", name, target.AccountInfo().Email)
		return nil
	}

	if err := claude.WriteSession(a.paths, target); err != nil {
		return err
	}

	a.writef("Đã chuyển sang %q (%s)\n", name, target.AccountInfo().Email)
	a.printReloadHint(ctx)
	return nil
}

// syncLiveBack copies the live tokens into the profile that owns them before
// a switch: Claude Code rotates refresh tokens, so the saved copy would
// otherwise stop working. It reports whether target is already active.
func (a *App) syncLiveBack(target string) (bool, error) {
	live, err := claude.ReadSession(a.paths)
	if errors.Is(err, claude.ErrNotLoggedIn) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	acct := live.AccountInfo()
	owner, ok := a.store.FindByUUID(acct.UUID)
	if !ok {
		return false, fmt.Errorf("tài khoản đang đăng nhập (%s) chưa được lưu — chạy 'ccs add' trước để không mất đăng nhập", acct.Email)
	}

	saved, err := a.store.Load(owner)
	if err != nil {
		return false, err
	}
	if !bytes.Equal(saved.Credentials, live.Credentials) {
		if err := a.store.Save(owner, live); err != nil {
			return false, err
		}
	}
	return owner == target, nil
}

// cmdAdd names the profile after the account's email when name is empty.
func (a *App) cmdAdd(name string) error {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return err
	}

	acct := live.AccountInfo()
	if name == "" {
		name = acct.Email
	}
	if err := checkProfileName(name); err != nil {
		return err
	}
	if owner, ok := a.store.FindByUUID(acct.UUID); ok && owner != name {
		return fmt.Errorf("tài khoản %s đã được lưu với tên %q (dùng 'ccs rm %s' nếu muốn đổi tên)", acct.Email, owner, owner)
	}

	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}
	if err := a.store.Save(name, live); err != nil {
		return err
	}

	a.writef("Đã lưu %q (%s)\n", name, acct.Email)
	return nil
}

func (a *App) cmdList() error {
	list, err := a.store.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		a.writeln("Chưa có tài khoản nào. Thêm bằng 'ccs login <email>'.")
		return nil
	}

	a.writef("Có %d tài khoản:\n", len(list))
	a.printProfiles(list, false)
	return nil
}

func (a *App) cmdCurrent() error {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return err
	}

	acct := live.AccountInfo()
	name, ok := a.store.FindByUUID(acct.UUID)
	if !ok {
		name = "(Chưa lưu)"
	}
	a.writef("%s\t%s\t%s\n", name, acct.Email, capitalize(acct.Plan))
	return nil
}

func (a *App) cmdRemove(input string) error {
	name, err := a.store.Resolve(input)
	if err != nil {
		return err
	}
	if !a.confirm(fmt.Sprintf("Xóa profile %q? [y/N] ", name)) {
		a.writeln("Đã hủy")
		return nil
	}
	if err := a.store.Remove(name); err != nil {
		return err
	}

	a.writef("Đã xóa %q (tài khoản đang đăng nhập không bị ảnh hưởng)\n", name)
	return nil
}

func (a *App) cmdLogin(ctx context.Context, email string) error {
	if email != "" && !claude.IsValidEmail(email) {
		return fmt.Errorf("email %q không hợp lệ", email)
	}
	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}

	// Save the outgoing account first: the login below overwrites its tokens.
	if _, err := a.saveLive(); err != nil && !errors.Is(err, claude.ErrNotLoggedIn) {
		return err
	}

	if err := claude.Login(ctx, email); err != nil {
		return err
	}

	name, err := a.saveLive()
	if err != nil {
		return err
	}

	a.writef("Đã đăng nhập và lưu profile %q\n", name)
	a.printReloadHint(ctx)
	return nil
}

// cmdLogout also deletes the account's profile, because logging out may
// revoke the tokens saved in it.
func (a *App) cmdLogout(ctx context.Context) error {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return err
	}

	acct := live.AccountInfo()
	name, saved := a.store.FindByUUID(acct.UUID)

	prompt := fmt.Sprintf("Đăng xuất %s khỏi Claude Code? [y/N] ", acct.Email)
	if saved {
		prompt = fmt.Sprintf("Đăng xuất %s khỏi Claude Code và xóa profile %q? [y/N] ", acct.Email, name)
	}
	if !a.confirm(prompt) {
		a.writeln("Đã hủy")
		return nil
	}

	if err := a.store.BackupOnce(a.paths); err != nil {
		return err
	}
	if err := claude.Logout(ctx); err != nil {
		return err
	}
	if saved {
		if err := a.store.Remove(name); err != nil {
			return err
		}
	}

	a.writef("Đã đăng xuất %s. Dùng 'ccs <tên>' hoặc 'ccs login' để vào tài khoản khác.\n", acct.Email)
	return nil
}

// saveLive updates the profile that owns the logged-in account, or creates
// one named after its email, and returns the profile name.
func (a *App) saveLive() (string, error) {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return "", err
	}

	acct := live.AccountInfo()
	name, ok := a.store.FindByUUID(acct.UUID)
	if !ok {
		name = acct.Email
		if err := checkProfileName(name); err != nil {
			return "", err
		}
		if _, err := a.store.Load(name); err == nil {
			return "", fmt.Errorf("profile %q đã tồn tại nhưng thuộc tài khoản khác", name)
		}
	}

	if err := a.store.Save(name, live); err != nil {
		return "", err
	}
	return name, nil
}

func (a *App) cmdMenu(ctx context.Context) error {
	list, err := a.store.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		a.writeln("Chưa có tài khoản nào. Thêm bằng 'ccs login <email>'.")
		a.writeln()
		a.printHelp()
		return nil
	}

	a.printProfiles(list, true)
	input := a.readLine("Chọn số (Enter để thoát): ")
	if input == "" {
		return nil
	}
	n, err := strconv.Atoi(input)
	if err != nil || n < 1 || n > len(list) {
		return fmt.Errorf("lựa chọn không hợp lệ: %q", input)
	}
	return a.cmdUse(ctx, list[n-1].Name)
}

func (a *App) cmdHelp(topic string) error {
	if topic == "" {
		a.printHelp()
		return nil
	}

	c, ok := findCommand(topic)
	if !ok {
		return fmt.Errorf("không có lệnh %q — xem 'ccs --help'", topic)
	}
	a.printCommandHelp(c)
	return nil
}

// checkProfileName also rejects command names, because "ccs <name>" would
// run the command instead of switching.
func checkProfileName(name string) error {
	if err := profile.ValidateName(name); err != nil {
		return err
	}
	if isCommandName(name) {
		return fmt.Errorf("tên %q trùng với lệnh của ccs, hãy chọn tên khác", name)
	}
	return nil
}

// activeUUID returns "" when Claude Code is logged out.
func (a *App) activeUUID() string {
	live, err := claude.ReadSession(a.paths)
	if err != nil {
		return ""
	}
	return live.AccountInfo().UUID
}
