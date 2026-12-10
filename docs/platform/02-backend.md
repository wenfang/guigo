# 02 实现一个 Backend

这一章面向“把一个新系统接到 Guigo 上”的开发者。目标不是实现所有能力，而是先让 **一个能开窗、能画帧、能退出** 的后端跑起来，再逐项补能力。

参考实现优先级：

1. `app/internal/linux/`：GTK + GLib，结构最直观，适合先读。
2. `app/internal/windows/`：Win32 + 消息循环，适合看 `Signal/Step/Wake`。
3. `app/internal/darwin/`：AppKit，适合看主线程与原生回调。
4. `app/internal/unsupported/`：所有能力的最小桩，适合照抄“不支持”的写法。

## 1. 注册与构建标签

后端包放在 `app/internal/<name>/`，并提供 `New() *Backend`。然后在 `app/backend_<os>.go` 里注册：

```go
//go:build myos && (amd64 || arm64)

package app

import (
    "github.com/wenfang/guigo/app/internal/myos"
    "github.com/wenfang/guigo/platform"
)

func newBackend() platform.Backend { return myos.New() }
```

构建标签必须与 `app/backend_other.go` 的否定条件互斥，否则同一平台会出现两个 `newBackend`。不要忘记同步 `backend_other.go` 的排除列表：

```go
//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64)) && \
//         !(windows && (amd64 || arm64)) && !js && !ios && !android && !myos
```

如果平台只支持部分架构，也写在标签里（现有后端都只支持 amd64/arm64）。

## 2. `Backend` 接口全景

`platform.Backend` 可以分成五组：

| 组 | 方法 | 说明 |
| --- | --- | --- |
| 标识与生命周期 | `Name`、`Init`、`Run`、`Quit` | `Init` 一次，`Run` 一次，`Quit` 让 `Run` 返回。 |
| 线程调度 | `IsMainThread`、`Signal`、`Step`、`Wake` | 核心的跨线程队列与嵌套循环依赖它们。 |
| 窗口 | `NewWindow`、`SetApplicationMenu`、`PopupMenu`、`UpdateMenuItem` | 菜单是应用级的，但弹出菜单属于某个窗口。 |
| 能力访问器 | `App`、`Dialogs`、`Clipboard`、`Shell`、`Screen`、`Theme`、`Power`、`Network`、`NowPlaying`、`Secrets`、`Applications`、`NewFileWatch`、`ReplaceFile`、`NewTray`、`RegisterHotkey`、`UnregisterHotkey`、`NotificationsSupported`、`ShowNotification`、`RemoveNotification`、`RemoveAllNotifications` | 必须返回非 nil 对象；不支持的方法返回 `ErrUnsupported`。 |

`Backend` 的实现体通常是一个结构体，持有：

```go
type Backend struct {
    h    platform.AppHandler
    opts platform.AppOptions

    // 主线程任务队列（后端自己的，不是核心的 Dispatch 队列）
    postedMu sync.Mutex
    posted   []func()

    // 核心 Signal 的合并标志
    signaled atomic.Bool

    // 主线程标识
    mainThread uint64

    running bool
    quitting bool

    windows map[uintptr]*window
    // ……原生句柄、剪贴板状态、托盘、通知……
}
```

## 3. `Init`：只做启动，不开窗

`Init` 的职责是“让进程具备进入事件循环的条件”，不是创建任何窗口：

```go
func (b *Backend) Init(h platform.AppHandler, opts platform.AppOptions) error {
    b.h, b.opts = h, opts

    if err := b.initNativeApp(); err != nil {
        return fmt.Errorf("guigo: cannot initialize the application: %w", err)
    }

    // 按 opts 配置应用级行为
    b.applyActivationPolicy(opts.ActivationPolicy) // macOS
    b.applyDMABUFRenderer(opts.DMABUFRenderer)     // Linux
    b.background = opts.Background

    b.mainThread = currentThreadID()

    // 关键：让 Init 期间排队的 Signal 不丢
    b.signalable.Store(true)
    b.Signal() // 冲刷一次核心队列

    return nil
}
```

检查清单：

- [ ] 原生应用对象已创建（`NSApplication`、`gtk_init`、`CoInitializeEx`、`UIApplicationMain` 的等价物）。
- [ ] 事件循环的句柄/消息窗口已建立，`Quit` 能打断它。
- [ ] `IsMainThread` 能正确回答。
- [ ] `Signal` 在 `Init` 前被调用不会崩，也不会丢任务。
- [ ] `opts.Name` 用于应用名（菜单、通知、窗口标题的默认值）。
- [ ] `opts.Background` 为 true 时，启动不抢前台（macOS/Windows 尤其）。
- [ ] 应用不需要的 GUI 运行库不强行加载；`Init` 阶段不要假设窗口内容。

**不要在 `Init` 里调用 `h.Ready()`。** 此时 `Run` 还没进入事件循环，核心创建的窗口会没有原生循环可跑。

## 4. `Run`：进入循环，调用一次 `Ready`

`Run` 的骨架：

```go
func (b *Backend) Run() error {
    b.running = true

    // 把 Ready 排到循环启动之后，而不是在 Run 开头直接调用
    b.post(func() {
        b.h.Ready()
    })

    err := b.runEventLoop() // 直到 Quit 或原生退出
    b.running = false
    return err
}
```

不同平台的“循环启动之后”：

| 平台 | 做法 |
| --- | --- |
| Linux | `g_idle_add` 一个回调，回调里 `h.Ready()`，再 `g_main_loop_run`。 |
| Windows | `PostMessage(appHwnd, WM_APP_READY, ...)`，消息处理里 `h.Ready()`，再 `GetMessage` 循环。 |
| macOS | `NSApplication` 完成启动的回调（`applicationDidFinishLaunching`）里 `h.Ready()`，再 `[NSApp run]`。 |
| 浏览器 | 页面加载完成后 `h.Ready()`，再进入 JS 事件等待。 |

`Run` 返回时必须保证：

- 原生循环已经退出；
- 不再有回调会调用核心（除非进程马上结束）；
- 返回 `nil` 表示正常退出；返回 error 会被 `app.Run` 记录/上报。

`Quit` 只需要让循环退出，不必在这里销毁所有窗口：

```go
func (b *Backend) Quit() {
    b.quitting = true
    b.stopEventLoop() // PostQuitMessage / g_main_loop_quit / [NSApp stop:]
}
```

核心在 `Quit` 之前已经走过 `QuitRequested` 和退出监听器，窗口的 `Closed` 由核心的销毁流程负责。后端要做的是让 `Run` 返回，并在可选接口 `ExitBackend.Exiting()` 里释放“不能带进进程退出”的资源（Windows 的窗口过程是 Go 函数，必须在进程退出前销毁窗口）。

## 5. `IsMainThread`、`Signal`、`Dispatch`

### 5.1 `IsMainThread`

必须在“运行 `Run` 的那个线程”上返回 true，在其它线程返回 false。实现方式：

| 平台 | 做法 |
| --- | --- |
| Linux | `syscall.Gettid() == syscall.Getpid()`（主 goroutine 就是进程主线程）。 |
| Windows | 在 `Init`/`Run` 里保存 `GetCurrentThreadId()`，之后比较。 |
| macOS | `pthread_main_np() != 0`。 |
| 浏览器 | 比较 goroutine ID（Go 的 main goroutine 是主线程）。 |
| 移动端 | 保存 UI 线程的 `pthread_t`/`Looper` 线程 ID，比较。 |

不要用“当前 goroutine 是否是启动 goroutine”这种不可靠的猜测；Go 运行时不保证 goroutine 与 OS 线程的固定关系，除非你 `runtime.LockOSThread()`。

### 5.2 `Signal` 与 `Dispatch`

要求：

- `Signal` 可从任意 goroutine 调用，必须廉价、无阻塞、可合并。
- `Signal` 之后，主线程必须调用一次 `h.Dispatch()`。
- `Dispatch` 会把核心队列 drain 到空；不要在 `Dispatch` 里再触发 `Signal` 造成自旋。
- 如果 `Signal` 在 `Init` 之前到达，必须记录并在 `Init` 后补一次。

Linux 参考实现：

```go
func (b *Backend) Signal() {
    if !b.signalable.Load() {
        return
    }
    if b.signaled.CompareAndSwap(false, true) {
        gIdleAddFull(0, dispatchCallback, 0, 0)
    }
}

func dispatchCallback() {
    b.signaled.Store(false)
    b.h.Dispatch()
}
```

Windows 参考实现：

```go
func (b *Backend) Signal() {
    if b.appHwnd == 0 || !b.signaled.CompareAndSwap(false, true) {
        return
    }
    PostMessage(b.appHwnd, wmAppDispatch, 0, 0)
}

// 窗口过程里
case wmAppDispatch:
    b.signaled.Store(false)
    b.h.Dispatch()
```

注意“先清标志，再 Dispatch”：`Dispatch` 执行期间新来的 `Signal` 应该能再排一次，否则会丢任务。

### 5.3 后端自己的 `post`

后端内部也可能从原生回调/goroutine 收到事件。建议实现一个和核心队列分离的 `post`：

```go
func (b *Backend) post(fn func()) {
    b.postedMu.Lock()
    b.posted = append(b.posted, fn)
    first := len(b.posted) == 1
    b.postedMu.Unlock()
    if first {
        b.wakeMainLoop()
    }
}

func (b *Backend) runPosted() {
    b.postedMu.Lock()
    fs := b.posted
    b.posted = nil
    b.postedMu.Unlock()
    for _, fn := range fs {
        fn()
    }
}
```

在主线程的事件处理里调用 `runPosted()`，然后才处理原生事件。这样后端逻辑和核心队列互不干扰。

## 6. `Step` 与 `Wake`：嵌套循环

`Step` 用于原生菜单、拖放、模态对话框等“外层被阻塞”的场景。要求：

- 阻塞到“处理了一个原生事件”或“`Wake` 被调用”；
- 不处理不属于当前嵌套循环的事件（不要递归跑整个主循环）；
- 可重入：嵌套菜单里再开菜单，也要工作。

Windows 的实现思路：

```go
func (b *Backend) Step() {
    MsgWaitForMultipleObjectsEx(0, nil, 500, qsAllInput, mwmoInputAvailable)
    for {
        if !PeekMessage(&m, 0, 0, 0, pmRemove) {
            return
        }
        if m.Message == WM_QUIT {
            PostQuitMessage(m.WParam)
            return
        }
        TranslateMessage(&m)
        DispatchMessage(&m)
    }
}

func (b *Backend) Wake() {
    PostMessage(b.appHwnd, wmAppWake, 0, 0)
}
```

Linux 可用 `g_main_context_iteration(nil, true)`；`Wake` 用 `g_main_context_wakeup(nil)`。

如果后端从不使用嵌套循环（例如某些移动端），也必须实现 `Step`，至少处理一次待处理事件，避免核心的通用代码在菜单/对话框路径上卡死。

## 7. `NewWindow`：创建，但不显示

`NewWindow` 的职责边界：

- 创建原生窗口与 `Surface`；
- 安装所有原生回调；
- 应用 `WindowOptions`（尺寸、样式、父子、模态、无边框、透明、置顶……）；
- **不要自动 `Show`**：`platform.WindowOptions` 没有显示标志；是 `app` 层根据 `app.WindowOptions.Hidden` 和首帧时机调用 `Show`/`ShowInactive`；
- 失败返回 error，不要 panic；
- 失败路径要销毁已经创建的原生对象。

骨架：

```go
func (b *Backend) NewWindow(o *platform.WindowOptions, h platform.WindowHandler) (platform.Window, error) {
    w := &window{b: b, h: h, opts: o}

    if err := w.createNative(o); err != nil {
        w.destroyNative()
        return nil, fmt.Errorf("guigo: cannot create window: %w", err)
    }

    w.surface = newSurface(w)

    b.windows[w.handle] = w
    return w, nil
}
```

几条容易踩的规则：

- `opts` 的生命周期：核心可能长期持有这个指针（`Window.opts`），不要修改它，也不要假设它只在调用期间有效。
- `o.Parent` 是另一个 `platform.Window`；类型断言失败时按“没有父窗口”处理，不要 panic。
- `o.Modal` 只对有关联父窗口的窗口有意义。
- `o.Flyout` 非 nil 表示这是托盘/菜单的浮出层，通常无边框、透明、可能不获取键盘；不要按普通窗口处理。
- `o.Panel` 是浮动面板：置顶、不占任务栏、macOS 上不激活应用也能拿键盘。
- `Window.Surface()` 必须返回非 nil。

## 8. 能力访问器与桩

`Backend` 的所有访问器都必须返回可用对象。推荐写法：

```go
func (b *Backend) Dialogs() platform.Dialogs { return dialogs{b} }

type dialogs struct{ b *Backend }

func (dialogs) ShowOpenDialog(parent platform.Window, opts *platform.OpenDialogOptions,
    cb func(paths []string, err error)) {
    cb(nil, platform.ErrUnsupported)
}
```

对于“完全没做”的能力，可以照抄 `app/internal/unsupported/` 的组织方式：每个接口一个空结构体，所有方法返回 `platform.ErrUnsupported` 或 `platform.Unsupported("...")`。

**回调必须被调用恰好一次**，即使失败。很多核心代码会等待回调来继续流程；静默不回调会造成永久等待。对话框、通知、分享、另存为、`PictureInPictureActive`、拖放 `Done` 都是如此。

### 可选的后端接口

不要为了“看起来完整”而实现这些接口；只在平台真正做到时实现：

| 接口 | 实现条件 |
| --- | --- |
| `platform.ExitBackend` | 进程退出前必须销毁原生窗口/释放不能跨退出存活的对象（Windows）。 |
| `platform.StyleBackend` | 能用应用提供的 CSS 定制系统控件（Linux GTK）。 |
| `platform.WindowButtonsBackend` | 能报告桌面标题栏按钮布局（Linux）。 |
| `platform.WindowStateBackend` | 能按像素恢复窗口位置，处理多屏不同缩放（Windows）。 |
| `platform.DeviceBackend` | 有触觉、系统栏、方向锁、分享、电池、导航栏按钮。 |
| `platform.NavigationBackend` | 有系统标签栏、导航栈、底部 sheet（手机）。 |
| `platform.PluginBackend` | 能调用插件原生代码。 |

## 9. 退出协议

按顺序理解：

1. 用户关最后一个窗口 / Cmd+Q / 注销；
2. 后端调用 `h.QuitRequested()`；
3. 返回 `false`：取消退出，继续运行；
4. 返回 `true`：核心触发 `OnBeforeQuit`/`OnWillQuit`，关闭窗口，刷新剪贴板，调用 `Backend.Quit()`；
5. 原生循环退出，`Run` 返回；
6. 核心的 `finish` 依次：停文件监视、关剪贴板、保存窗口状态、触发 `OnQuit`、调用 `ExitBackend.Exiting()`（如果实现）、关闭主线程循环。

`Terminating` 是另一条路径：系统强制结束（注销/关机），`Run` 不会返回。核心在这里跑退出监听器并收尾。后端收到原生“即将终止”通知时调用 `h.Terminating()`，不要试图阻止进程退出。

`Quit` 可以从任何核心回调里调用（例如 `QuitRequested` 返回 true 后核心调用它），所以它必须能安全地在“已经处于事件处理中”时打断循环。

## 10. 最小验收

在继续写 Surface 之前，先确认这些行为：

- [ ] 应用启动后只调用一次 `Ready`。
- [ ] `WhenReady` 里创建窗口不 panic。
- [ ] 窗口出现在正确位置，`Hidden` 窗口不显示。
- [ ] 关闭最后一个窗口能退出进程（或触发 `OnWindowAllClosed`）。
- [ ] 从后台 goroutine 调用 `app` API 不死锁（`Signal` → `Dispatch` 生效）。
- [ ] 原生菜单打开时，应用仍在绘制（`Step` 工作）。
- [ ] 未实现的能力返回 `ErrUnsupported`，而不是 panic/nil。
- [ ] `ExitBackend.Exiting` 后进程干净退出，没有原生回调再进来。

下一章进入窗口契约：[03 Window](03-window.md)。
