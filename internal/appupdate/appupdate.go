// Package appupdate is the Android side of 安心果's self-hosted app update:
// it reads the installed version, asks for the "install unknown apps"
// permission, and hands a downloaded APK to the system package installer.
package appupdate

// Installer installs an APK the app downloaded, after the user confirms the
// system's install dialog.
//
//mygo:native
type Installer interface {
	// VersionCode is the installed app's versionCode.
	VersionCode() (int64, error)
	// CanInstall reports whether this app may prompt to install packages.
	CanInstall() (bool, error)
	// OpenSettings opens the system's "install unknown apps" screen for
	// this app.
	OpenSettings() error
	// Install opens the system installer on apkPath. The user confirms the
	// install; the app may be replaced while it runs.
	Install(apkPath string) error
}
