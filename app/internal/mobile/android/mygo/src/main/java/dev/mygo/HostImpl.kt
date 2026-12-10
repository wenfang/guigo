// The calls Go makes of the host (HostCalls), on the UI thread.

package dev.mygo

import android.Manifest
import android.app.Activity
import android.app.AlertDialog
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.UiModeManager
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.MutableContextWrapper
import android.content.pm.ActivityInfo
import android.content.pm.PackageManager
import android.content.res.Configuration
import android.graphics.BitmapFactory
import android.graphics.Color
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.net.Uri
import android.os.BatteryManager
import android.os.Build
import android.os.PowerManager
import android.provider.OpenableColumns
import android.provider.Settings
import android.system.Os
import android.text.format.DateFormat
import android.util.Log
import android.view.HapticFeedbackConstants
import android.view.View
import android.view.WindowManager
import android.webkit.MimeTypeMap
import android.widget.FrameLayout
import androidx.core.content.FileProvider
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.core.view.WindowInsetsCompat
import java.io.File
import java.util.Calendar
import java.util.Locale

object HostImpl : HostCalls {
    /** The Activity showing the app, null while none does. */
    var activity: Activity? = null
        private set
    lateinit var app: Context
        private set

    /** The context of the views, which follows the Activity. */
    private lateinit var context: MutableContextWrapper
    lateinit var root: FrameLayout
        private set
    val windows = HashMap<Long, HostWindow>()
    private var started = false
    /** Whether Android made the Activity again after ending the process. */
    var restoring = false

    // What covers the screen's edges, in pixels: the system's bars and
    // the cutout, and the keyboard.
    var bars = androidx.core.graphics.Insets.NONE
        private set
    var ime = androidx.core.graphics.Insets.NONE
        private set

    private const val ASK_NOTIFICATIONS = 0x6d7a
    private var pendingNotes = ArrayList<NotifyCall>()

    /** Readies what outlives Activities, from the first thing to start the process. */
    private fun prepare(c: Context) {
        if (::app.isInitialized) return
        run {
            app = c.applicationContext
            context = MutableContextWrapper(c)
            root = FrameLayout(context)
            ViewCompat.setOnApplyWindowInsetsListener(root) { _, insets ->
                bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
                ime = insets.getInsets(WindowInsetsCompat.Type.ime())
                Navigation.insetsChanged()
                insets
            }
            root.addOnLayoutChangeListener { _, l, t, r, b, ol, ot, or, ob ->
                if (r - l != or - ol || b - t != ob - ot) for (w in windows.values) w.reportSize()
            }
        }
    }

    fun attach(a: Activity) {
        activity = a
        prepare(a)
        context.baseContext = a
        (root.parent as? android.view.ViewGroup)?.removeView(root)
        root.setBackgroundColor(themeColor(android.R.attr.colorBackground))
        a.setContentView(root)
        ViewCompat.requestApplyInsets(root)
        Navigation.attachActivity(a)
    }

    fun detach(a: Activity) {
        if (activity === a) {
            Navigation.detachActivity()
            activity = null
        }
    }

    /** Starts Go with no window to show, for what runs in the background. */
    fun startHeadless(c: Context) {
        if (started) return
        DevLibrary.find(c)
        prepare(c)
        startGo(c, null)
    }

    /** Starts Go once per process, with the environment a launch passes (mygo dev). */
    fun startGo(a: Context, intent: Intent?) {
        if (started) return
        started = true
        // The system keeps the night mode an app set from Android 12 on,
        // past its process and a reboot, but Go starts following the
        // system, as below 12 and elsewhere: Run applies what the app
        // sets before it.
        if (Build.VERSION.SDK_INT >= 31) {
            (app.getSystemService(Context.UI_MODE_SERVICE) as UiModeManager).setApplicationNightMode(UiModeManager.MODE_NIGHT_AUTO)
        }
        val files = a.filesDir.absolutePath
        val cache = a.cacheDir.absolutePath
        // Android sets none of these, which os.UserHomeDir, UserConfigDir,
        // UserCacheDir and TempDir read.
        app.registerReceiver(object : android.content.BroadcastReceiver() {
            override fun onReceive(c: Context, i: Intent) {
                // As the system's zone changes, the default of Java keeps the old one.
                java.util.TimeZone.setDefault(null)
                Go.send(Event.timeZoneChanged(java.util.TimeZone.getDefault().id))
            }
        }, android.content.IntentFilter(Intent.ACTION_TIMEZONE_CHANGED))
        Os.setenv("HOME", files, true)
        Os.setenv("XDG_CONFIG_HOME", files, true)
        Os.setenv("XDG_CACHE_HOME", cache, true)
        Os.setenv("TMPDIR", cache, true)
        // Only mygo dev's, in a debug build: the Activity is exported, and any
        // app could otherwise set a proxy for this one's traffic.
        val debuggable = a.applicationInfo.flags and android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE != 0
        if (debuggable) {
            intent?.getStringExtra("mygo.env")?.split('\n')?.forEach { line ->
                val i = line.indexOf('=')
                if (i > 0) Os.setenv(line.substring(0, i), line.substring(i + 1), true)
            }
        }
        registerPlugins()
        // The first launch of a version copies the app's resources, which may
        // be many: off the UI thread, which Android watches. Events sent
        // meanwhile wait for the backend.
        val ctx = a.applicationContext
        Thread {
            val dir = Resources.extract(ctx)
            // Not by a view's post: with no Activity, the root is in no window
            // and would hold it until one comes.
            android.os.Handler(android.os.Looper.getMainLooper()).post {
                Os.setenv("MYGO_RESOURCES", dir, true)
                MyGoNative.start(ctx)
            }
        }.start()
    }

    fun themeColor(attr: Int): Int {
        val a = (activity ?: context).obtainStyledAttributes(intArrayOf(attr))
        val c = a.getColor(0, Color.WHITE)
        a.recycle()
        return c
    }

    val density get() = app.resources.displayMetrics.density

    /** The window in front: the visible window highest on screen. */
    fun front(): HostWindow? {
        Navigation.topSheetWindow()?.let { return it }
        return windows.values.filter { it.view.isShown }.maxByOrNull { w ->
            var depth = 0
            var v: View? = w.view
            while (v != null && v !== root) {
                val parent = v.parent as? android.view.ViewGroup ?: break
                depth = depth * 64 + parent.indexOfChild(v)
                v = parent
            }
            depth
        }
    }

    /** Hears the system's back, while something in the app takes it. */
    var backCallback: androidx.activity.OnBackPressedCallback? = null

    /** The system's back goes to the app, or leaves it, as predictive back shows beforehand. */
    fun updateBack() {
        val f = front()
        backCallback?.isEnabled = Navigation.canPop() || (f as? SurfaceWindow)?.backAvailable == true
    }

    /** Android's back: the window in front's page goes back, or the app takes it. */
    fun back(): Boolean {
        if (Navigation.back()) return true
        val w = front() ?: return false
        val r = Go.ask(Event.backPressed(w.id)) ?: return false
        return BackPressedReply(r).handled
    }

    override fun timeZone(): TimeZoneReply {
        val r = TimeZoneReply()
        r.id = java.util.TimeZone.getDefault().id
        return r
    }

    /**
     * Whether the app has something on screen in the Activity, which the
     * splash waits for (MyGoActivity.holdSplash).
     */
    @Volatile var drew = false

    /**
     * A new Activity shows the app's windows, and waits anew for something
     * on screen (drew), as for none yet: a surface Go draws on is made anew
     * with it, empty until Go's first frame on it, while a web view keeps
     * the page it showed. The Activity is not attached yet: what shows is
     * what is visible under the root.
     */
    fun activityCreated() {
        val shown = windows.values.filter { w ->
            generateSequence(w.view) { it.parent as? View }.takeWhile { it !== root }.all { it.visibility == View.VISIBLE }
        }
        drew = false
    }

    /** Go presented its first frame on a window's surface, as it was made or made anew. */
    override fun firstFrame(c: FirstFrameCall) {
        drew = true
        surface(c.id)?.drawn()
    }

    override fun appInfo(): AppInfoReply {
        val r = AppInfoReply()
        val pm = app.packageManager
        val info = pm.getPackageInfo(app.packageName, 0)
        r.name = app.applicationInfo.loadLabel(pm).toString()
        r.version = info.versionName ?: ""
        r.identifier = app.packageName
        r.filesDir = app.filesDir.absolutePath
        r.cacheDir = app.cacheDir.absolutePath
        r.tempDir = app.cacheDir.absolutePath
        r.documentsDir = (app.getExternalFilesDir(null) ?: app.filesDir).absolutePath
        r.resourcesDir = Resources.dir(app).absolutePath
        val locales = app.resources.configuration.locales
        r.languages = (0 until locales.size()).map { locales[it].toLanguageTag() }
        val format = Locale.getDefault(Locale.Category.FORMAT)
        r.regionLocale = format.toLanguageTag()
        r.firstWeekday = (Calendar.getInstance(format).firstDayOfWeek - 1).toLong()
        r.hourCycle = if (DateFormat.is24HourFormat(app)) 24L else 12L
        r.system = "Android"
        r.systemVersion = Build.VERSION.RELEASE
        r.model = Build.MODEL
        r.restoring = restoring
        r.background = activity == null // the system started it for a task
        return r
    }

    override fun theme(): ThemeReply {
        val r = ThemeReply()
        val c = (activity ?: app).resources.configuration
        r.dark = (if (nightMode != 0) nightMode else c.uiMode and Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES
        val accent = if (Build.VERSION.SDK_INT >= 31) app.getColor(android.R.color.system_accent1_600) else themeColor(android.R.attr.colorAccent)
        r.accent = argbToRGBA(accent)
        r.reduceMotion = Settings.Global.getFloat(app.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f) == 0f
        if (Build.VERSION.SDK_INT >= 34) {
            r.increaseContrast = (app.getSystemService(Context.UI_MODE_SERVICE) as UiModeManager).contrast > 0.5f
        }
        r.textScale = c.fontScale.toDouble()
        return r
    }

    /**
     * Below Android 12, the night mode the app chose
     * (Configuration.UI_MODE_NIGHT_YES or _NO), or 0 to follow the system's.
     * UiModeManager.setApplicationNightMode does it from Android 12 on.
     */
    var nightMode = 0

    override fun setAppearance(c: SetAppearanceCall) {
        if (Build.VERSION.SDK_INT < 31) {
            nightMode = when (c.source) {
                "dark" -> Configuration.UI_MODE_NIGHT_YES
                "light" -> Configuration.UI_MODE_NIGHT_NO
                else -> 0
            }
            // After the call, as the system's change would come.
            android.os.Handler(android.os.Looper.getMainLooper()).post {
                val a = activity as? MyGoActivity
                if (a != null) a.nightModeChanged() else Go.send(Event.themeChanged())
            }
            return
        }
        val ui = app.getSystemService(Context.UI_MODE_SERVICE) as UiModeManager
        ui.setApplicationNightMode(
            when (c.source) {
                "dark" -> UiModeManager.MODE_NIGHT_YES
                "light" -> UiModeManager.MODE_NIGHT_NO
                else -> UiModeManager.MODE_NIGHT_AUTO
            }
        )
    }

    override fun screen(): ScreenReply {
        val r = ScreenReply()
        val m = app.resources.displayMetrics
        r.width = m.widthPixels / m.density.toDouble()
        r.height = m.heightPixels / m.density.toDouble()
        r.scale = m.density.toDouble()
        return r
    }

    override fun log(c: LogCall) {
        Log.println(if (c.error) Log.ERROR else Log.INFO, "mygo", c.line)
    }

    // Windows.

    override fun createWindow(c: CreateWindowCall): CreateWindowReply {
        val r = CreateWindowReply()
        try {
            val w = if (c.viewType.isNotEmpty()) {
                PluginViewWindow(context, c.id, PluginHost.makeView(c.viewType, context, c.id, c.viewArgs)
                    ?: throw IllegalArgumentException("no view ${c.viewType} in this app"))
            } else {
                SurfaceWindow(context, c.id)
            }
            if (c.hasBackground) {
                w.fill = rgbaToARGB(c.background)
                w.setBackground(w.fill)
            }
            windows[c.id] = w
            if (c.parent != 0L) surface(c.parent)?.hold(w)
        } catch (e: Throwable) {
            r.error = "mygo: ${e.message ?: e.toString()}"
        }
        return r
    }

    override fun placeViews(c: PlaceViewsCall) { surface(c.id)?.placeViews(c.places) }

    override fun showWindow(c: ShowWindowCall) {
        val w = windows[c.id] ?: return
        Navigation.show(w)
        w.insetsChanged()
        updateBack()
    }

    override fun hideWindow(c: HideWindowCall) {
        val w = windows[c.id] ?: return
        Navigation.hide(w)
        updateBack()
    }

    override fun closeWindow(c: CloseWindowCall) {
        val w = windows.remove(c.id) ?: return
        val holder = w.holder
        if (holder != null) {
            holder.release(w)
            w.close()
            return
        }
        Navigation.hide(w)
        Navigation.forget(w)
        w.close()
    }

    override fun setTitle(c: SetTitleCall) { windows[c.id]?.let { Navigation.setTitle(it, c.title) } }
    override fun createTabs(c: CreateTabsCall) = Navigation.createTabs(c.id, context)
    override fun addTab(c: AddTabCall) { windows[c.window]?.let { Navigation.addTab(c.id, it, c.title, c.icon) } }
    override fun showTabs(c: ShowTabsCall) = Navigation.showTabs(c.id)
    override fun selectTab(c: SelectTabCall) { Navigation.tabs[c.id]?.select(c.index.toInt()) }
    override fun setTabBadge(c: SetTabBadgeCall) = Navigation.setBadge(c.id, c.index.toInt(), c.badge)
    override fun setTabTitle(c: SetTabTitleCall) = Navigation.setTabTitle(c.id, c.index.toInt(), c.title)
    override fun closeTabs(c: CloseTabsCall) = Navigation.closeTabs(c.id)
    override fun pushWindow(c: PushWindowCall) {
        val p = windows[c.parent] ?: return
        val w = windows[c.child] ?: return
        Navigation.push(w, p, c.title, c.animated, c.hideTabs)
        updateBack()
    }
    override fun setStack(c: SetStackCall): SetStackReply {
        windows[c.id]?.let { Navigation.setStack(it, c.titles, c.hideTabs) }
        return SetStackReply()
    }
    override fun stackShown(c: StackShownCall) {}
    override fun setTitleScroll(c: SetTitleScrollCall) {}
    override fun popWindow(c: PopWindowCall) {
        windows[c.id]?.let { Navigation.pop(it, c.animated) }
        updateBack()
    }
    override fun presentSheet(c: PresentSheetCall) {
        val w = windows[c.child] ?: return
        Navigation.presentSheet(w, c.detents, c.noGrabber, c.noDismiss, c.cornerRadius)
        updateBack()
    }
    override fun dismissSheet(c: DismissSheetCall) {
        windows[c.id]?.let { Navigation.dismissSheet(it, c.animated) }
        updateBack()
    }
    override fun setSheetDetent(c: SetSheetDetentCall) {
        windows[c.id]?.let { Navigation.setSheetDetent(it, c.index.toInt()) }
    }

    override fun setBackground(c: SetBackgroundCall) {
        val w = windows[c.id] ?: return
        val argb = rgbaToARGB(c.color)
        w.fill = argb
        w.setBackground(argb)
        Navigation.backgroundChanged(w)
    }

    override fun focus(c: FocusCall) {
        windows[c.id]?.view?.requestFocus()
    }

    // Native UI.

    private fun surface(id: Long) = windows[id] as? SurfaceWindow

    override fun requestFrame(c: RequestFrameCall) { surface(c.id)?.requestFrame() }
    // Choreographer ticks at the display's rate: the content draws nothing
    // on the refreshes between the frames it asked for.
    override fun setFrameRate(c: SetFrameRateCall) {}
    override fun setTextInput(c: SetTextInputCall) { surface(c.id)?.setTextInput(c) }
    override fun setCursor(c: SetCursorCall) { surface(c.id)?.setCursor(c.cursor) }
    override fun accessibilityChanged(c: AccessibilityChangedCall) { surface(c.id)?.accessibilityChanged(c.focus) }
    override fun announce(c: AnnounceCall) { (front()?.view ?: root).announceForAccessibility(c.text) }
    override fun showMenu(c: ShowMenuCall) { surface(c.id)?.showMenu(c) }
    override fun hideMenu(c: HideMenuCall) { surface(c.id)?.hideMenu() }
    override fun setBackAvailable(c: SetBackAvailableCall) {
        surface(c.id)?.backAvailable = c.on
        updateBack()
    }
    override fun showMagnifier(c: ShowMagnifierCall) { surface(c.id)?.showMagnifier(c) }
    override fun hideMagnifier(c: HideMagnifierCall) { surface(c.id)?.hideMagnifier() }
    override fun textMetrics(c: TextMetricsCall): TextMetricsReply = Text.metrics(c)
    override fun measureText(c: MeasureTextCall): MeasureTextReply = Text.measure(c)
    override fun textAdvances(c: TextAdvancesCall): TextAdvancesReply = Text.advances(c)
    override fun measureTextRun(c: MeasureTextRunCall): MeasureTextRunReply = Text.measureRun(c)
    override fun drawText(c: DrawTextCall): DrawTextReply = Text.draw(c)
    override fun registerFont(c: RegisterFontCall): RegisterFontReply = Text.register(c)
}

/** 0xRRGGBBAA, as Go writes colors, to Android's 0xAARRGGBB. */
fun rgbaToARGB(v: Long): Int = (((v and 0xff) shl 24) or ((v ushr 8) and 0xffffff)).toInt()

fun argbToRGBA(c: Int): Long = ((c.toLong() and 0xffffff) shl 8) or ((c.toLong() ushr 24) and 0xff)
