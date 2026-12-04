//go:build windows

package notify

import "os"

// Clickable reports whether clicking a notification opens its Link.
const Clickable = true

const (
	appIDKey  = `HKCU:\Software\Classes\AppUserModelId\` + AppID
	schemeKey = `HKCU:\Software\Classes\` + Scheme
)

// toastScript registers the app ID, so the toast is shown as "Toa" rather
// than as PowerShell, and with a link the toaswitch: scheme, so clicking runs
// toa. Then it shows the toast. Everything comes from the environment and is
// set through the XML DOM, so no text is ever parsed as XML or as script.
// Windows PowerShell 5.1 loads the WinRT toast API without any module.
const toastScript = `$ErrorActionPreference = 'Stop'
$key = '` + appIDKey + `'
if (-not (Test-Path $key)) { New-Item -Path $key -Force | Out-Null }
New-ItemProperty -Path $key -Name DisplayName -Value 'Toa' -PropertyType String -Force | Out-Null
if ($env:TOA_NOTIFY_EXE) { New-ItemProperty -Path $key -Name IconUri -Value $env:TOA_NOTIFY_EXE -PropertyType String -Force | Out-Null }

if ($env:TOA_NOTIFY_LINK -and $env:TOA_NOTIFY_EXE) {
  $scheme = '` + schemeKey + `'
  New-Item -Path "$scheme\shell\open\command" -Force | Out-Null
  Set-Item -Path $scheme -Value 'URL:Toa'
  New-ItemProperty -Path $scheme -Name 'URL Protocol' -Value '' -PropertyType String -Force | Out-Null
  Set-Item -Path "$scheme\shell\open\command" -Value ('"' + $env:TOA_NOTIFY_EXE + '" ` + OpenURLFlag + ` "%1"')
}

[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
$doc = New-Object Windows.Data.Xml.Dom.XmlDocument
$doc.LoadXml('<toast><visual><binding template="ToastGeneric"><text/><text/></binding></visual></toast>')
$t = $doc.GetElementsByTagName('text')
$t.Item(0).AppendChild($doc.CreateTextNode($env:TOA_NOTIFY_TITLE)) | Out-Null
$t.Item(1).AppendChild($doc.CreateTextNode($env:TOA_NOTIFY_BODY)) | Out-Null
if ($env:TOA_NOTIFY_LINK) {
  $root = $doc.DocumentElement
  $root.SetAttribute('activationType', 'protocol')
  $root.SetAttribute('launch', $env:TOA_NOTIFY_LINK)
  if ($env:TOA_NOTIFY_BUTTON) {
    $actions = $doc.CreateElement('actions')
    $action = $doc.CreateElement('action')
    $action.SetAttribute('content', $env:TOA_NOTIFY_BUTTON)
    $action.SetAttribute('activationType', 'protocol')
    $action.SetAttribute('arguments', $env:TOA_NOTIFY_LINK)
    $actions.AppendChild($action) | Out-Null
    $root.AppendChild($actions) | Out-Null
  }
}
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('` + AppID + `').Show([Windows.UI.Notifications.ToastNotification]::new($doc))
`

func show(n Note) error {
	var env []string
	if exe, err := os.Executable(); err == nil {
		env = append(env, "TOA_NOTIFY_EXE="+exe) // The icon, and what links run.
	}
	return run(n, env, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", toastScript)
}

// Forget removes the app ID and the link scheme registered by Show;
// uninstalling calls it.
func Forget() error {
	return run(Note{}, nil, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
		`Remove-Item -Path '`+appIDKey+`', '`+schemeKey+`' -Recurse -ErrorAction SilentlyContinue`)
}
