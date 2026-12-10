# 07 测试与排错

本章给后端实现者、`platform` 维护者和应用开发者一份可执行的验证路径。原则：**能在无窗口环境测的逻辑，不要依赖显示器；必须开窗的测试，明确标记并给出运行环境。**

## 1. 五分钟快速验证

在仓库根目录：

```bash
go build ./...
go vet ./...
go test ./platform/...
go test ./app/...
go test ./ui/...
```

数据竞争：

```bash
go test -race ./platform/...
go test -race ./app/...
```

只改 `platform` 时，至少跑：

```bash
go test ./platform/... ./platform/transfer ./platform/media
```

> `go test ./...` 会包含依赖 cgo/系统库的包（如 `ui/uivet`）。在最小 CI 容器里先按包跑，确认缺的是系统依赖还是代码问题。

## 2. 测试分层

| 层 | 包/位置 | 能测什么 | 推荐命令 |
| --- | --- | --- | --- |
| 纯数据/协议 | `platform/transfer`、`platform`（`*_test.go`） | 格式协商、懒 provider、文件 URL、快捷键解析、点击计数 | `go test ./platform/...` |
| 应用核心 | `app` | 生命周期、窗口状态、菜单、通知、单实例、深链 | `go test ./app/...` |
| UI 核心 | `ui` | 布局、绘制、事件、文本、动画、无障碍树 | `go test ./ui/...` |
| 离屏渲染 | `ui.NewTester(view, w, h)` | 像素级断言、点击/键盘/滚动、截图对比 | `go test ./ui -run TestXxx` |
| 平台后端 | `app/internal/<os>` | 真实窗口、菜单、文件对话框、拖放、剪贴板 | 需要显示环境，见第 3 节 |
| 媒体引擎 | `ui/video` | 解码、时钟、seek、状态机 | `go test ./ui/video`（无框架时测 `ErrUnsupported`） |
| 纹理/帧源 | `platform/texture`、`platform/imagesrc` | 表面生命周期、watch、回收 | `go test ./platform/texture ./platform/imagesrc` |

### 2.1 离屏 UI 测试

```go
func TestButton(t *testing.T) {
    clicked := false
    tt := ui.NewTester(func() {
        ui.Button("OK", func() { clicked = true })
    }, 200, 80)

    if err := tt.Click("OK"); err != nil { t.Fatal(err) }
    if !clicked { t.Fatal("not clicked") }
    img := tt.Image() // *image.RGBA
    _ = img
}
```

- `NewTester` 不需要窗口系统，适合 CI；
- 用 `tt.Image()` 做像素断言，避免依赖字体渲染的精确像素时留容差；
- 需要真实输入/焦点/IME 的行为，仍要在平台后端做一次手工或集成测试。

### 2.2 后端冒烟测试

后端没有统一的 `platformtest` 包，建议每个平台目录自带 `*_test.go`，至少覆盖：

- [ ] `Init` 成功；`Ready` 在 `Run` 后触发一次；
- [ ] `NewWindow` 创建 → `Show` → `Handle` 非零 → `Close` 后句柄失效；
- [ ] 尺寸/缩放变化触发 `Resized`，`FramePixels` 与 UI 一致；
- [ ] 关闭按钮走 `ShouldClose`；拒绝关闭时窗口仍在；
- [ ] 最小化/最大化/全屏/还原的状态回调；
- [ ] 剪贴板读写、`WatchChanges` 停止后不再回调；
- [ ] 拖放：悬停不读字节、放置读取、取消 `Done` 一次；
- [ ] 菜单/托盘/快捷键至少一条路径；
- [ ] 退出时 `Exiting` 被调用，窗口/表面全部释放。

## 3. 各平台运行环境

### 3.1 Linux

运行时依赖：

- **GTK 4.14+**：Debian/Ubuntu `libgtk-4-1`，Fedora/Arch `gtk4`；
- 视频：GStreamer 1.x + base/good plugins（`gstreamer1.0-plugins-base`、`gstreamer1.0-plugins-good`）；
- 可选：`gtk4-layer-shell`（Wayland 面板/浮动窗口）、`xdg-desktop-portal`（全局快捷键）。

缺少 GTK 时，`Init` 返回可读错误，例如：

```text
guigo: cannot open display (is DISPLAY or WAYLAND_DISPLAY set?)
cannot load libgtk-4.so.1: ... (install GTK 4.14 or later: libgtk-4-1 on Debian/Ubuntu, gtk4 on Fedora and Arch)
```

无头 CI：

```bash
xvfb-run -a -s "-screen 0 1280x1024x24" go test ./app/...
# Wayland 环境或需要 portal 时：
dbus-run-session -- xvfb-run -a go test ./app/...
```

### 3.2 Windows

- 纯 Win32 + DirectComposition，无额外运行时依赖；
- 高 DPI：后端负责 DPI awareness，UI 只用 DIP；
- 无桌面会话的 CI 不能创建真实窗口，核心测试请用无窗口包。

### 3.3 macOS

- AppKit 必须在主线程；不要在 `init` 里创建窗口；
- 首次运行可能弹权限（辅助功能、屏幕录制、通知），测试前手动授权；
- CI 上跑 UI 测试需要已登录的图形会话，或只用离屏 `ui.NewTester`。

### 3.4 交叉编译检查

纯 Go 后端可以交叉编译检查接口是否齐全：

```bash
GOOS=windows GOARCH=amd64 go build ./...
GOOS=darwin  GOARCH=arm64 go build ./...
```

含 cgo 的包（如 `ui/uivet`）在交叉编译时可能被跳过或需要对应工具链；以 `go build ./platform/... ./app/...` 为准。

## 4. 常见问题

### 4.1 窗口能开但全黑/没有内容

按顺序检查：

1. `WindowOptions.Surface` 是否为 true（`Content` 非空时 `app.NewWindow` 会自动设置）；
2. 内容是否在 `Attached` 事件里创建；`Size` 是否非零；
3. `SurfaceEvent` 是否返回 true？返回 false 表示未处理，后端可能丢弃该帧；
4. 是否调用了 `Frame` 并提交（`Present`/`SurfaceDamage`）；
5. `FramePixels` 是否用 `ceil(width*scale)`，与 UI 的取整一致；
6. 缩放变化后是否重建了表面/缓冲区。

### 4.2 点击/键盘没有反应

- 窗口是否 `Focused`，`AcceptMouse` 是否为 true；
- 命中测试是否返回了元素；覆盖层是否拦截；
- `SurfaceEvent` 的坐标是否是 **DIP**、原点在内容区左上角；
- 键盘事件是否设置了正确的 `Key`/`Code`/`Modifiers`；文本输入是否设置 `Text`；
- 输入法候选框是否在 `Focused` 时提供 `CursorRect`。

### 4.3 菜单/托盘/快捷键不工作

- 菜单回调是否在 `OnReady` 之后设置；`SetApplicationMenu` 是否被调用；
- 回调是否在主线程；是否被 `nil` 判断跳过；
- 全局快捷键：Linux Wayland 需要 portal 和应用已安装（有 desktop entry）；否则返回明确错误；
- 托盘：部分 Linux 桌面没有 StatusNotifier 宿主，图标不会显示，这属于环境限制。

### 4.4 剪贴板为空/退出后丢失

- X11 **没有剪贴板管理器**时，进程退出后内容消失，`Flush`/持久化返回 `platform.ErrClipboardPersistence`；
- 写入后是否保留了 `Data` 的所有权？`WriteData` 之后不要再改源数据；
- 读取是否在所有者变化时返回 `platform.ErrClipboardChanged`；
- `WatchChanges` 是否只注册了一个？重复注册返回错误。

### 4.5 拖放不开始/没有 `Done`

- `StartDataDrag` 需要窗口显示**原生 UI**：Surface 已创建且 `AttachContent` 已完成；
- 需要指针手势：从鼠标按下后的移动开始，不能凭空调用；
- 同一时刻只允许一个原生拖放；重复开始返回 “a native data drag is already active”；
- 应用层同步校验失败（窗口已关闭、数据为空等）**不会**调用 `Done`，要检查返回值；
- 后端 `DragRequest.Done` 必须恰好一次，取消时 `Canceled`/`Escaped` 为 true。

### 4.6 视频黑屏/没有声音

- 先看 `player.Err()` 和 `video.ErrUnsupported`；
- Linux 是否装了 GStreamer base/good；`gst-inspect-1.0` 能否列出解码器；
- 浏览器是否允许自动播放（有声音的视频可能需要用户手势）；
- 视频元素是否可见；静音视频在窗口不可见时会被暂停；
- HLS 仅在 macOS/Windows/浏览器可用；其他平台用 MP4/WebM。

### 4.7 窗口关闭时报错/崩溃

- `errClosed`（“guigo: window has been closed”）表示在销毁后调用了窗口方法；回调里先判断；
- `SurfaceEvent` 里不要保存 `ev` 指针到异步 goroutine；
- `Done`/`ShouldClose` 里不要同步等待主线程的另一个调用（会死锁）；
- 退出顺序：先停后台任务，再 `window.Close()`，最后 `app.Quit()`。

### 4.8 高 DPI 模糊/尺寸不对

- 所有 UI 尺寸用 DIP；像素尺寸只出现在 `FramePixels`、`Picture`、`Texture.Size`；
- `FramePixels` 必须 `ceil`，不要用 `int()` 截断；
- 缩放变化要重建表面，并重新上报 `Resized`；
- 纹理 `Present` 的尺寸是像素，`ui.Image` 自己换算。

## 5. 调试开关

| 变量 | 作用 |
| --- | --- |
| `DISPLAY` / `WAYLAND_DISPLAY` | Linux 选择显示服务器；没有则 `Init` 失败。 |
| `GDK_BACKEND` | 强制 `x11` 或 `wayland`，用于复现后端差异。 |
| `GUIGO_GPU=0` / `GUIGO_GPU=1` | 禁用/强制 GPU 渲染路径（Linux）。 |
| `GSK_RENDERER=cairo` | 强制 GTK 的 CPU 渲染器，排除 GPU 驱动问题。 |
| `GUIGO_LOCALE` | 覆盖界面语言，测试本地化。 |
| `GUIGO_DIRECTION` | 覆盖布局方向（LTR/RTL）。 |
| `GUIGO_RESOURCES` | 指定资源目录，测试未打包运行。 |

日志建议：

```go
log.SetFlags(log.LstdFlags | log.Lmicroseconds)
log.Printf("backend=%s window=%v scale=%.2f", platform.Name(), h, scale)
```

不要在每帧打印；用一次性的状态变化日志。

## 6. 最小复现模板

报告后端问题时，附上：

1. 操作系统、显示服务器（X11/Wayland/Windows/macOS）、缩放比例；
2. `platform.Name()` 和后端版本；
3. GTK/GStreamer 版本（Linux）；
4. 最小 `main.go`：只创建一个窗口、一个元素、一个事件；
5. 期望行为与实际行为；
6. 如果是绘制问题，附 `ui.NewTester` 的截图或 `ui.NewRecorder` 的输出；
7. 如果是崩溃，附 goroutine dump（`SIGQUIT`）和是否只在关闭时发生。

## 7. 提交前清单

- [ ] `go build ./...`、`go vet ./...` 通过；
- [ ] `go test ./platform/... ./app/... ./ui/...` 通过；
- [ ] 改了并发路径：`go test -race` 通过；
- [ ] 新导出 API：注释说明线程/生命周期，示例可编译；
- [ ] 新后端：实现全部必需接口，能力访问器不为 nil；
- [ ] 错误统一用 `platform.ErrUnsupported` / `guigo:` 前缀；
- [ ] 窗口/表面/纹理在关闭路径释放，无 goroutine 泄漏；
- [ ] 文档同步更新（本目录对应章节）。

---

返回：[README](README.md)。
