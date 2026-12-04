//go:build windows

package notify

import "os"

// toastScript registers the app ID, so the toast is shown as "Toa" rather
// than as PowerShell, then shows a toast with the title and body from the
// environment. Windows PowerShell 5.1 can load the WinRT toast API without
// any module.
const toastScript = `$ErrorActionPreference = 'Stop'
$key = 'HKCU:\Software\Classes\AppUserModelId\` + AppID + `'
if (-not (Test-Path $key)) { New-Item -Path $key -Force | Out-Null }
New-ItemProperty -Path $key -Name DisplayName -Value 'Toa' -PropertyType String -Force | Out-Null
if ($env:TOA_NOTIFY_ICON) { New-ItemProperty -Path $key -Name IconUri -Value $env:TOA_NOTIFY_ICON -PropertyType String -Force | Out-Null }
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
$doc = New-Object Windows.Data.Xml.Dom.XmlDocument
$doc.LoadXml('<toast><visual><binding template="ToastGeneric"><text/><text/></binding></visual></toast>')
$t = $doc.GetElementsByTagName('text')
$t.Item(0).AppendChild($doc.CreateTextNode($env:TOA_NOTIFY_TITLE)) | Out-Null
$t.Item(1).AppendChild($doc.CreateTextNode($env:TOA_NOTIFY_BODY)) | Out-Null
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('` + AppID + `').Show([Windows.UI.Notifications.ToastNotification]::new($doc))
`

func show(title, body string) error {
	var env []string
	if exe, err := os.Executable(); err == nil {
		env = append(env, "TOA_NOTIFY_ICON="+exe) // The toast shows the icon of toa.exe.
	}
	return run(title, body, env, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", toastScript)
}

// Forget removes the app ID registered by Show; uninstalling calls it.
func Forget() error {
	return run("", "", nil, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
		`Remove-Item -Path 'HKCU:\Software\Classes\AppUserModelId\`+AppID+`' -Recurse -ErrorAction SilentlyContinue`)
}
