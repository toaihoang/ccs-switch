package cli

import (
	"errors"
	"strings"

	"claude-switch/internal/config"
	"claude-switch/internal/i18n"
)

// langEnv overrides the saved language for one run or one machine.
const langEnv = "CCS_LANG"

type langSource int

const (
	sourceSystem langSource = iota
	sourceConfig
	sourceEnv
)

// resolveLang applies the precedence CCS_LANG, then 'ccs lang', then the
// system language. Unknown values are ignored rather than reported, so a typo
// never stops ccs from starting.
func resolveLang(env, configured string, detect func() i18n.Lang) (i18n.Lang, langSource) {
	if l, ok := i18n.Parse(env); ok {
		return l, sourceEnv
	}
	if l, ok := i18n.Parse(configured); ok {
		return l, sourceConfig
	}
	return detect(), sourceSystem
}

func (a *App) cmdLang(arg string) error {
	if arg == "" {
		a.writeln(a.t(msgLangCurrent, a.lang.Name(), a.lang, a.t(a.langSourceKey())))
		return nil
	}

	cfg, err := config.Load(a.configPath)
	if err != nil {
		return err
	}

	chosen, ok := i18n.Parse(arg)
	switch {
	case strings.EqualFold(arg, "auto"):
		cfg.Language = ""
	case ok:
		cfg.Language = string(chosen)
	default:
		return errors.New(a.t(msgErrInvalidLang, arg))
	}
	if err := config.Save(a.configPath, cfg); err != nil {
		return err
	}

	a.lang, a.langSource = resolveLang(a.getenv(langEnv), cfg.Language, a.detectLang)
	if cfg.Language == "" {
		a.writeln(a.t(msgLangAuto, a.detectLang().Name()))
	} else {
		a.writeln(a.t(msgLangSet, chosen.Name()))
	}
	if a.langSource == sourceEnv {
		a.writeln(a.t(msgLangEnvOverride, a.getenv(langEnv)))
	}
	return nil
}

func (a *App) langSourceKey() msgKey {
	switch a.langSource {
	case sourceEnv:
		return msgLangSourceEnv
	case sourceConfig:
		return msgLangSourceConfig
	}
	return msgLangSourceSystem
}
