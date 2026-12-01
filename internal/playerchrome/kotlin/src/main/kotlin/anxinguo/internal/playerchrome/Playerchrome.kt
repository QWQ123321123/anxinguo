package anxinguo.internal.playerchrome

import android.graphics.Color
import android.os.Build
import android.view.WindowManager
import dev.mygo.HostImpl
import dev.mygo.Native

// AndroidWindow makes the window behind the player black, including the
// strip a display cutout takes, and lets the picture draw into that strip.
// MyGo's content keeps its controls out of the same insets.
fun makeWindow(): Window = AndroidWindow()

private class AndroidWindow : Window {
    private val activity get() = Native.activity

    override fun enter() {
        activity?.runOnUiThread {
            val a = activity ?: return@runOnUiThread
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                val lp = a.window.attributes
                lp.layoutInDisplayCutoutMode =
                    WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
                a.window.attributes = lp
            }
            a.window.statusBarColor = Color.TRANSPARENT
            a.window.navigationBarColor = Color.TRANSPARENT
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                // No white scrim behind the transparent bars.
                a.window.isStatusBarContrastEnforced = false
                a.window.isNavigationBarContrastEnforced = false
            }
            // The window's root fills the screen behind MyGo's padded
            // content; black there removes the white strip around the
            // picture on phones with a cutout.
            a.window.setBackgroundDrawable(android.graphics.drawable.ColorDrawable(Color.BLACK))
            a.window.decorView.setBackgroundColor(Color.BLACK)
            HostImpl.root.setBackgroundColor(Color.BLACK)
        }
    }

    override fun leave() {
        activity?.runOnUiThread {
            val a = activity ?: return@runOnUiThread
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                val lp = a.window.attributes
                lp.layoutInDisplayCutoutMode =
                    WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_DEFAULT
                a.window.attributes = lp
            }
            a.window.decorView.setBackgroundColor(Color.TRANSPARENT)
            a.window.setBackgroundDrawable(
                android.graphics.drawable.ColorDrawable(HostImpl.themeColor(android.R.attr.colorBackground)),
            )
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                a.window.isStatusBarContrastEnforced = true
                a.window.isNavigationBarContrastEnforced = true
            }
            HostImpl.root.setBackgroundColor(HostImpl.themeColor(android.R.attr.colorBackground))
        }
    }
}
