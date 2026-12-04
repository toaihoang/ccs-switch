package cli

import (
	"fmt"

	"toa/internal/i18n"
)

// msgKey identifies a user-facing text in the message catalogs.
type msgKey int

const (
	msgNone msgKey = iota // Empty text, e.g. an example without a comment.

	// General help.
	msgHelpTitle
	msgSecUsage
	msgSecAliases
	msgSecDescription
	msgSecFlags
	msgSecExamples
	msgUsageMenu
	msgUsageSwitch
	msgUsageRun
	msgFlagHelp
	msgFlagVersion
	msgExMenu
	msgExSwitch
	msgExLogin
	msgExList
	msgExLang
	msgHelpFooter
	msgGroupAccounts
	msgGroupAuth
	msgGroupSetup
	msgGroupOther
	msgArgName
	msgArgEmail
	msgArgCommand
	msgArgArgument
	msgArgLanguage
	msgArgOnOff
	msgArgLabel
	msgArgNewName
	msgArgLong
	msgArgShell
	msgLsExJSON
	msgCompletionShort
	msgCompletionLong
	msgCompletionExPowerShell
	msgCompletionExBash
	msgCompletionExZsh
	msgErrUnknownShell

	// Command help.
	msgUseShort
	msgUseLong
	msgUseExFull
	msgUseExPrefix
	msgLsShort
	msgLsLong
	msgRefreshShort
	msgRefreshLong
	msgRefreshExAll
	msgRefreshExOne
	msgCurrentShort
	msgCurrentLong
	msgAddShort
	msgAddLong
	msgAddExEmail
	msgAddExCustom
	msgRmShort
	msgRmLong
	msgLoginShort
	msgLoginLong
	msgLogoutShort
	msgLogoutLong
	msgInstallShort
	msgInstallLong
	msgUninstallShort
	msgUninstallLong
	msgLangShort
	msgLangLong
	msgLangExShow
	msgLangExVi
	msgLangExEn
	msgLangExAuto
	msgHelpShort
	msgHelpLong
	msgVersionShort
	msgVersionLong
	msgUpdateShort
	msgUpdateLong
	msgStatusLineShort
	msgStatusLineLong
	msgStatusLineExOn
	msgStatusLineExOff
	msgStatusLineExShow
	msgDoctorShort
	msgDoctorLong
	msgLabelShort
	msgLabelLong
	msgLabelExSet
	msgLabelExShow
	msgLabelExClear
	msgRenameShort
	msgRenameLong
	msgLsExShort
	msgLsExLong
	msgArgRunCommand
	msgRunShort
	msgRunLong
	msgRunExName
	msgRunExCommand
	msgRunExProject
	msgScheduleShort
	msgScheduleLong
	msgScheduleExOn
	msgScheduleExOff
	msgScheduleExShow
	msgTrayShort
	msgTrayLong
	msgTrayExOn
	msgTrayExOff
	msgTrayExShow
	msgTrayOn
	msgTrayOff
	msgTrayShown
	msgTrayHidden
	msgTrayAutostartYes
	msgTrayAutostartNo
	msgTrayOpen
	msgTrayAutostart
	msgTrayQuit
	msgTrayNoAccounts
	msgTrayNeedsSignIn
	msgTraySwitchFailed
	msgErrTrayUnsupported
	msgErrTrayFailed

	// Command output.
	msgAlreadyUsing
	msgSwitched
	msgSaved
	msgNoAccounts
	msgSavedAccountsOne
	msgSavedAccountsMany
	msgNotSaved
	msgDeletePrompt
	msgCanceled
	msgDeleted
	msgLoggedInSaved
	msgLogoutPrompt
	msgLogoutDeletePrompt
	msgLoggedOut
	msgMenuPrompt
	msgMenuAdd
	msgMenuNoMatch
	msgMenuKeys
	msgMenuFilter
	msgMenuFilterKeys
	msgReloadHint
	msgLegendActive
	msgPersonalAccount
	msgLabelSession
	msgLabelWeekly
	msgLabelLimits
	msgLabelLogin
	msgUsageNone
	msgResetsIn
	msgResetsAt
	msgDurationHM
	msgDurationM
	msgUpdatedNow
	msgUpdatedMinutes
	msgUpdatedHours
	msgUpdatedDays
	msgExpired
	msgToday
	msgInOneDay
	msgInDays
	msgLoginRevoked
	msgRefreshDone
	msgRefreshDoneNoDate
	msgRefreshActive
	msgRefreshBusy
	msgRefreshRevoked
	msgRefreshFailed
	msgUseRevoked
	msgStatusNotLoggedIn
	msgStatusNotSaved
	msgStatusNeedSignIn
	msgStatusLineOn
	msgStatusLineOff
	msgStatusLineAlreadyOff
	msgStatusLineNotOurs
	msgStatusLinePrompt
	msgUpdateChecking
	msgUpdateDevBuild
	msgUpToDate
	msgUpdating
	msgUpdated
	msgUpdateAvailable
	msgDoctorTitle
	msgDoctorAllGood
	msgDoctorVersion
	msgDoctorNotInstalled
	msgDoctorHintInstall
	msgDoctorInstalledDiffers
	msgDoctorHintUseInstalled
	msgDoctorManyOnPath
	msgDoctorHintPath
	msgDoctorDevBuild
	msgDoctorUpdateUnknown
	msgDoctorUpdateAvailable
	msgDoctorUpToDate
	msgDoctorNoClaude
	msgDoctorClaudeFound
	msgDoctorConfigDir
	msgDoctorClaudeRunning
	msgDoctorNotLoggedIn
	msgDoctorLoggedIn
	msgDoctorLiveNotSaved
	msgDoctorRevoked
	msgDoctorExpiring
	msgDoctorRenewalOff
	msgDoctorSealed
	msgDoctorNotSealed
	msgDoctorUnreadable
	msgDoctorSealedKeychain
	msgDoctorKeychainLocked
	msgDoctorProfilesOK
	msgDoctorStatusLineOff
	msgDoctorStatusLineOther
	msgDoctorStatusLineBroken
	msgDoctorStatusLineOn
	msgLabelShow
	msgLabelNone
	msgLabelSet
	msgLabelCleared
	msgRenameSame
	msgRenamed
	msgColName
	msgColEmail
	msgColLabel
	msgColPlan
	msgColSession
	msgColWeek
	msgNoteRevoked
	msgRunStarting
	msgRunStartingAlone
	msgRefreshRunning
	msgScheduleOn
	msgScheduleOff
	msgScheduleAlreadyOff
	msgScheduleStatusOn
	msgScheduleStatusOff
	msgScheduleLastRun
	msgScheduleRunRevoked
	msgScheduleRunFailed
	msgScheduleNeverRun
	msgScheduleWhenWindows
	msgScheduleWhenCron
	msgScheduleWhenMac
	msgScheduleAutoOn
	msgDoctorScheduleOff
	msgDoctorScheduleOn
	msgDoctorScheduleStale
	msgNotifyRevokedTitle
	msgNotifyRevokedOne
	msgNotifyRevokedMany
	msgNotifyRevokedOneClick
	msgNotifyRevokedManyClick
	msgNotifyButtonSignIn
	msgNotifyButtonOpen
	msgSignInAgainPrompt

	// Installation.
	msgWelcome
	msgInstallPrompt
	msgInstalling
	msgInstalledAt
	msgAddedToPath
	msgAddToPath
	msgAddToPathZsh
	msgAddedToStartMenu
	msgAddedToApps
	msgAddFirstPrompt
	msgAddAnotherPrompt
	msgBrowserHint
	msgEmailPrompt
	msgAllSet
	msgClaudeMissing
	msgSaveCurrentPrompt
	msgCouldNotSave
	msgNextSteps
	msgStep1
	msgStep2
	msgStep3
	msgStep4
	msgUninstallPrompt
	msgUninstalled
	msgPressEnter

	// Language.
	msgLangCurrent
	msgLangSourceEnv
	msgLangSourceConfig
	msgLangSourceSystem
	msgLangSet
	msgLangAuto
	msgLangEnvOverride

	// Errors.
	msgErrNotLoggedIn
	msgErrNoProfile
	msgErrInvalidName
	msgErrAmbiguous
	msgErrClaudeMissing
	msgErrClaudeFailed
	msgErrInvalidEmail
	msgErrWrongArgs
	msgErrUnknownFlag
	msgErrUnknownCommand
	msgErrNotSaved
	msgErrAlreadySavedAs
	msgErrProfileTaken
	msgErrInvalidChoice
	msgErrNameIsCommand
	msgErrInstallFailed
	msgErrUninstallFailed
	msgErrInvalidLang
	msgErrRefreshOff
	msgErrRefreshSome
	msgErrStatusLineTaken
	msgErrUpdateCheck
	msgErrUpdateFailed
	msgErrDoctorProblems
	msgErrInvalidLabel
	msgErrProfileExists
	msgErrProfileBusy
	msgErrKeychainLocked
	msgErrRunActive
	msgErrRunRevoked
	msgErrRunBusy
	msgErrRunStart
	msgErrRunWhich
	msgErrToaFileEmpty
	msgErrUseRunning
	msgErrScheduleFailed
	msgErrBadLink
	msgErrScheduleAdmin

	msgCount // Must stay last; the catalog test uses it.
)

var catalogs = map[i18n.Lang]map[msgKey]string{
	i18n.English:    catalogEN,
	i18n.Vietnamese: catalogVI,
}

// t returns the text for key in the app's language, falling back to English.
func (a *App) t(key msgKey, args ...any) string {
	text, ok := catalogs[a.lang][key]
	if !ok {
		text = catalogEN[key]
	}
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(text, args...)
}
