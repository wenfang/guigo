# 01 架构与线程模型

## 1. `platform` 在栈里的位置

`platform` 的包注释把它自己称为 **“最底层”**，这不是说它接近硬件，而是说它是依赖图里的汇聚点：

```text
             ┌──────────────────────────────┐
             │            app               │  生命周期、窗口、菜单、托盘、对话框
             └───────────┬──────────────────┘
                         │
      ┌──────────────────┴───────────────────┐
      │              platform                │  纯 Go 契约：接口、值类型、错误
      └───────▲──────────────────▲───────────┘
              │                  │
   ┌──────────┴───────┐   ┌──────┴─────────────────────────┐
   │       ui         │   │  app/internal/darwin|linux|... │
   │ 场景、布局、绘制  │   │  真正调用 Cocoa/GTK/Win32/...   │
   └──────────────────┘   └────────────────────────────────┘
```

两条最重要的依赖规则：

- **`ui` 不能 import 任何系统框架**。它需要窗口、剪贴板、视频、原生纹理时，只通过 `platform.Surface`、`platform.Clipboard`、`platform/media.Engine`、`platform/imagesrc` 这些抽象。
- **`platform` 不能 import `app` 或 `ui`**。它只依赖标准库、`i18n` 和少量纯数据包（`platform/transfer`、`platform/surface` 的 `Conn`），这样后端可以独立编译。

具体到目录：

| 路径 | 职责 |
| --- | --- |
| `platform/*.go` | 所有跨平台接口和值类型：`Backend`、`Window`、`Surface`、`Menu`、`Dialog`、`Clipboard`、`Screen`、`Theme`…… |
| `platform/surface/` | `surface.Conn`：宿主（`app`）与内容（`ui`）之间的连接结构；以及自动化插件用的 `Automated` 接口。 |
| `platform/transfer/` | 与格式无关的剪贴板/拖放数据模型（不可变 `Data`、惰性 `Item`、格式常量）。 |
| `platform/media/` | 视频引擎契约 `Engine`、`Picture`、`State`；`mediatest` 是跑视频测试的辅助包。 |
| `platform/imagesrc/` | 让 `ui.Image` 能显示“别处画好的帧”的密封接口（`Frames`、`Mark`、`Enable`）。 |
| `platform/texture/` | 原生 GPU 纹理句柄；`ui.Image` 通过 `imagesrc.Frames` 绘制它。 |
| `app/internal/darwin/` | macOS/iOS 后端（AppKit）。 |
| `app/internal/linux/` | Linux 后端（GTK）。 |
| `app/internal/windows/` | Windows 后端（Win32 + DirectComposition）。 |
| `app/internal/mobile/` | iOS/Android 后端（UIKit/Android View）。 |
| `app/internal/web/` | 浏览器（`GOOS=js`）后端。 |
| `app/internal/unsupported/` | 未移植平台的兜底后端：所有能力返回 `ErrUnsupported`。 |

`app/backend_<os>.go` 是唯一的注册点：

```go
// app/backend_linux.go
//go:build linux && !android && (amd64 || arm64)

func newBackend() platform.Backend { return linux.New() }
```

新增平台时，需要同时补一个带对应构建标签的 `backend_<os>.go`，否则会落到 `backend_other.go` 的 `unsupported.New()`。

## 2. 窗口内容：Surface

窗口只有一种内容：`platform.Surface`，由 `ui` 在软件或 GPU 上自绘。后端负责创建原生窗口与 Surface，把像素/纹理显示出来，并把输入事件送回内容。

| 约定 | 说明 |
| --- | --- |
| `Window.Surface()` | 非 `nil`；核心在窗口创建后立即接线内容。 |
| 谁使用 | `app.WindowOptions.Content`（`ui.Content`）；为 nil 时核心创建空 Surface。 |
| 网页内容 | 不存在。没有 Page 契约、脚本注入或 WebView 运行时。 |

在核心侧，`app/content.go` 的接线逻辑是：

```go
n := w.native.Surface()
if n == nil {
    panic("guigo: the backend " + backend().Name() +
        " created no surface for the window's Content")
}
w.conn = &surface.Conn{ /* 大量宿主回调 */ }
w.content.AttachContent(w.conn)
```

硬约束：**`NewWindow` 返回的 `Window.Surface()` 必须非 nil**，否则应用会 panic。

## 3. 主线程模型

`platform` 包注释里的总规则是：

> 除非方法自己另作说明，所有方法都必须在主（UI）线程调用；所有 handler 回调也都在主线程调用。负责“跳回主线程”的是公共包（`app`），不是后端。

这句话有两个方向，必须同时成立：

- **核心 → 后端**：`app` 的公开 API（`app.NewWindow`、`window.SetTitle`、`clipboard.ReadText`……）在调用 `platform` 之前，已经用 `onMain`/`postMain` 回到了主线程。后端方法里可以直接碰原生对象。
- **后端 → 核心**：后端调用 `WindowHandler`、`AppHandler`、`TrayHandler` 时，必须已经在主线程上。原生事件循环本来就在主线程，所以通常自然满足；但如果你把工作丢到自己的 goroutine，就必须先 post 回主线程。

### 3.1 可以从任意 goroutine 调用的例外

以下方法/变量是明确线程安全的：

| 名称 | 说明 |
| --- | --- |
| `Backend.IsMainThread()` | 判断调用者是否在主线程。 |
| `Backend.Signal()` | 请求后端在主线程调用 `AppHandler.Dispatch()`。 |
| `Backend.Wake()` | 唤醒阻塞在 `Backend.Step()` 的线程。 |
| `Backend.Secrets()` | 可在 `Init` 之前、任意 goroutine 调用。 |
| `Backend.Applications()` | `Init` 返回后可从任意 goroutine 调用（核心里就是放到主线程外读磁盘）。 |
| `Backend.NewFileWatch(...)` | 可在 `Init` 之前、任意 goroutine 调用；`notify` 会在后端自己的 goroutine 上被调用。 |
| `Backend.ReplaceFile(...)` | 可在 `Init` 之前、任意 goroutine 调用。 |
| `media.Engine.Close()` | 在没有其它调用进行时，可从任意 goroutine 调用。 |
| `texture.Texture.Present()` | 任意 goroutine；引用所有权转移给 surface。 |

除此之外，**不要**假设任何方法是线程安全的。

### 3.2 `Signal` 与 `Dispatch`

核心有一个“主线程任务队列”。当后台 goroutine 调用 `app` 的某个 API 时，`app` 把闭包排进队列，然后调用 `backend.Signal()`。后端必须：

1. 线程安全地记录“有一次待处理信号”；
2. 尽快让主线程回到事件循环；
3. 在主线程上调用一次 `h.Dispatch()`；
4. `Dispatch()` 会把队列 **drain 到空**（核心实现如此），所以多次 `Signal` 可以合并成一次 `Dispatch`。

Linux 后端的写法可以作为模板：

```go
func (b *Backend) Signal() {
    if b.signalable.Load() && b.signaled.CompareAndSwap(false, true) {
        gIdleAddFull(0, dispatchCallback, 0, 0) // 让主循环空闲时执行
    }
}

// 主线程
func dispatchCallback() {
    b.signaled.Store(false)
    b.h.Dispatch()
}
```

Windows 后端则用 `PostMessage(hwnd, wmAppDispatch, 0, 0)`，消息处理里先清标志再 `h.Dispatch()`。

**常见错误**：在 `Init` 完成前收到 `Signal` 却没有记录，导致启动阶段排队的任务永远不执行。Linux 的做法是 `Init` 末尾直接 `Signal()` 一次冲刷队列；Windows 则在 `Init` 里保存 `appHwnd` 后才允许 `Signal`。你的后端也必须选一种方式保证“`Init` 期间的信号不丢”。

### 3.3 `Step` 与 `Wake`

这两个方法只用于 **嵌套事件循环**：原生菜单跟踪、Windows 的拖放循环、macOS 的模态面板等。外层代码在等待某个原生调用返回时，仍需要让核心的绘制/定时器继续跑，就会调用：

```go
for !done {
    backend.Step() // 处理至少一个原生事件，或被 Wake 唤醒
}
```

- `Step` 只在主线程调用，必须 **阻塞到至少处理了一个原生事件，或 `Wake` 被调用**；不能忙等，也不能永远不返回。
- `Wake` 可从任意 goroutine 调用，用来打断 `Step`。
- 如果平台没有嵌套循环，`Step` 至少应处理一次待处理事件；不要写成空函数，否则嵌套等待会卡死。

### 3.4 后端自己的后台任务

后端可能也有自己的 goroutine（文件监视、异步 I/O、系统回调）。这些任务不能直接调用核心 handler，也不能直接碰 UI 对象。正确做法是：

```go
b.post(func() {
    // 这里已经在主线程
    w.h.Resized()
})
```

`post` 是后端自己的队列，和核心的 `Dispatch` 队列是两回事；不要把后端的任务塞进 `h.Dispatch()` 期待它执行——那个队列属于核心。

## 4. 应用生命周期

```text
app.Run()
 │
 ├─ Backend.Init(handler, opts)      ← 只一次，主线程，早于 Run
 │    初始化原生应用、注册窗口类、建立任务队列
 │
 ├─ Backend.Run()                    ← 进入原生事件循环
 │    │
 │    ├─ h.Ready()                   ← 启动完成，只一次
 │    │    └─ App.WhenReady 回调
 │    │         └─ NewWindow(...)     ← 此后才允许创建窗口
 │    │
 │    ├─ 事件循环：输入、绘制、定时器、Dispatch
 │    │
 │    ├─ h.QuitRequested()           ← 用户/系统请求退出
 │    │    └─ false：取消；true：核心准备退出
 │    │
 │    └─ h.Terminating()             ← 系统即将杀进程（注销/关机），Run 不再返回
 │
 └─ Run 返回
```

各阶段的保证：

| 阶段 | 保证 |
| --- | --- |
| `Init` | 只调用一次；主线程；此时还没有窗口；返回 error 会让 `app.Run` 失败。 |
| `Run` | 只调用一次；主线程；负责调用一次 `h.Ready()`；返回即进程退出前。 |
| `Ready` | 只在启动完成后调用；必须已进入事件循环；核心在这里创建 `WhenReady` 窗口。 |
| `NewWindow` | 只在 `Ready` 之后调用；主线程；失败返回 error，由核心 panic 并带上后端名字。 |
| `QuitRequested` | 用户关最后一个窗口、Cmd+Q、注销等都会触发；返回 `true` 才继续退出。 |
| `Terminating` | 系统强制结束（注销/关机）；`Run` 不会返回；核心在这里跑退出监听器并收尾。 |
| `Quit` | 由核心调用，让 `Run` 返回；后端也可以响应原生退出消息自行结束循环。 |

`app.App.IsReady()` 只有在 `Ready` 之后才为 true。主线程在未 ready 时调用 `app.NewWindow` 会 panic：

```text
guigo: NewWindow called before the application is ready; create windows in App.WhenReady
```

非主线程调用则会先等待 ready，不会 panic。

## 5. 错误模型

`platform` 用错误表达“平台不支持”，而不是用 nil 或空实现：

```go
var ErrUnsupported error = unsupportedError{}

// 后端用自己的话包装，errors.Is(err, platform.ErrUnsupported) 仍为 true
func Unsupported(message string) error
```

约定：

- 不支持的**能力**返回 `platform.ErrUnsupported` 或 `platform.Unsupported("...")`；调用方用 `errors.Is` 判断。
- 不支持的**可选接口**根本不要实现（见下一节），而不是实现后返回错误。
- 真正失败（文件不存在、权限拒绝、原生调用返回错误）原样返回带上下文的 error。
- panic 只用于程序员错误（例如在错误线程调用、`NewWindow` 在 ready 前调用）；不要用 panic 表示“这个平台做不到”。

另有两个专用错误：

```go
platform.ErrNotificationsDenied  // 用户不允许通知
```

## 6. 能力探测：接口隔离

`platform.Backend` 里有大量访问器（`Dialogs()`、`Clipboard()`、`Shell()`……）。它们必须 **永远返回可用的对象**，不能返回 nil。做不到的能力由对象的方法返回 `platform.ErrUnsupported`。

更细的能力用**可选接口**表达，核心和 `ui` 通过类型断言探测：

```go
if b, ok := backend().(platform.ExitBackend); ok {
    b.Exiting()
}

if s, ok := conn.Surface.(platform.PacedSurface); ok {
    s.FrameNow()
}
```

这类接口包括（后端侧）：

| 接口 | 用途 |
| --- | --- |
| `platform.ExitBackend` | 进程退出前释放原生资源（Windows 的窗口尤其需要）。 |
| `platform.StyleBackend` | 用应用样式表定制系统控件（Linux GTK CSS）。 |
| `platform.WindowButtonsBackend` | 报告桌面把最小化/最大化/关闭按钮放在标题栏哪一侧。 |
| `platform.WindowStateBackend` | 用像素恢复窗口位置（多显示器不同缩放）。 |
| `platform.DeviceBackend` | 触觉、系统栏、屏幕方向、分享、电池、导航栏按钮。 |
| `platform.NavigationBackend` | 手机的标签栏、窗口栈、底部 sheet。 |
| `platform.PluginBackend` | 调用插件原生代码。 |

Surface 侧的可选接口更多，见 [04 Surface](04-surface.md) 的“可选能力接口”一节。

实现原则：**只实现你的平台真正能做好的接口。** 半吊子实现会让 `ui` 走进它以为可用的路径，比不支持更糟。

## 7. 数据所有权速查

跨过 `platform` 边界的数据，遵循以下规则：

| 数据 | 规则 |
| --- | --- |
| `PresentPixels` 的 `pix` | 只在调用期间有效；后端要拷贝，不能长期持有。 |
| `UpdateAccessibility` 的 `*AccessTree` | 只在调用期间有效；需要保留就深拷贝。 |
| `SchemeRequest.Body` | 后端持有整个请求体；处理器读完后关闭。 |
| `SchemeResponder.Write` | 主线程调用，必须发生在 `Respond` 之后。 |
| `transfer.Data` | 不可变；读取可在任意 goroutine；惰性 provider 在主线程调用。 |
| `DragRequest.Preview` | 预乘 BGRA；后端在拖放期间持有拷贝。 |
| `media.Picture` | 有效到下一次 `Frame` 或 `Engine.Close`；不要跨帧保存。 |
| `Image`/`Bitmap` 像素 | 由 `ui` 管理；后端只在呈现调用期间读取。 |

这些规则在第 04～06 章会分别展开。
