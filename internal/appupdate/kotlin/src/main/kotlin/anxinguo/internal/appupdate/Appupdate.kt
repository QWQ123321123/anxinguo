package anxinguo.internal.appupdate

import android.content.Intent
import android.net.Uri
import android.provider.Settings
import androidx.core.content.FileProvider
import dev.mygo.Native
import java.io.File

// The Android implementation of the self-hosted update's installer: the
// version for the manifest's versionCode, the "install unknown apps"
// permission, and the system install dialog for a downloaded APK.
fun makeInstaller(): Installer = AndroidInstaller()

private class AndroidInstaller : Installer {
    private val ctx get() = Native.context

    override fun versionCode(): Long =
        ctx.packageManager.getPackageInfo(ctx.packageName, 0).longVersionCode

    override fun canInstall(): Boolean =
        ctx.packageManager.canRequestPackageInstalls()

    override fun openSettings() {
        ctx.startActivity(
            Intent(
                Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                Uri.parse("package:${ctx.packageName}"),
            ).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
        )
    }

    override fun install(apkPath: String) {
        // MyGo's host declares the FileProvider with this authority, and
        // its cache-path covers the whole cache directory.
        val uri = FileProvider.getUriForFile(
            ctx,
            "${ctx.packageName}.mygo.files",
            File(apkPath),
        )
        ctx.startActivity(
            Intent(Intent.ACTION_VIEW)
                .setDataAndType(uri, "application/vnd.android.package-archive")
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
        )
    }
}
