# 03 Window

这一章讲 `platform.Window`：一个原生窗口的生命周期、显示/关闭协议、`WindowHandler` 回调。

窗口的内容只有一种：`platform.Surface`，由 `ui` 在 GPU 上自绘。后端不创建、不嵌入任何网页视图。

## 1. `WindowOptions` 必读字段

`WindowOptions` 是核心与后端之间唯一的窗口配置。字段很多，按用途分组：

### 几何

| 字段 | 含义 |
| --- | --- |
| `X, Y` | 左上角坐标（DIP）。都为 0 且 `Center` 为 true 时居中。 |
| `StateBounds *Rect` | 由 `WindowStateBackend` 恢复出的**像素**矩形；非 nil 时覆盖 `X/Y/Width/Height`。 |
| `Width, Height` | 窗口尺寸（DIP）。 |
| `UseContentSize` | 宽高描述内容区而不是整个窗口（含标题栏/边框）。 |
| `MinSize, MaxSize` | 最小/最大尺寸（DIP）。 |
| `Center` | 是否居中。 |
| `CornerRadius` | 无边框窗口的圆角半径（DIP）；macOS 会裁剪内容/材质，Windows 11 用系统圆角。 |

### 行为开关

`Resizable`、`Movable`、`Minimizable`、`Maximizable`、`Closable`、`Focusable`、`Fullscreenable`、`AlwaysOnTop`、`FullScreen`、`Maximized`、`SkipTaskbar`、`AutoHideMenu`、`HasShadow`、`Frameless`、`Transparent`、`ConsumeActivationClick` 都是“期望状态”，后端应在窗口创建时应用，并在 `SetXxx/IsXxx` 中保持一致。

### 外观

- `BackgroundColor`：页面/内容出现前绘制的颜色；nil 用平台默认。
- `TitleBarStyle`：`"default"`、`"hidden"`、`"hiddenInset"`。
- `TitleBarHeight`、`HideWindowButtons`、`TrafficLightPosition`：隐藏标题栏时的控件布局。
- `Vibrancy`、`VibrancyTint`、`Opacity`：材质与透明度。
- `Icon` 相关通过 `Window.SetIcon` 设置，不在创建选项里。

### 关系与特殊窗口

- `Parent`：父窗口。类型断言失败时按无父处理。
- `Modal`：仅在有父窗口时有意义。
- `Flyout`：托盘/菜单浮出层，通常无边框、透明、可能不获取键盘。
- `Panel`：浮动面板，置顶、不占任务栏；macOS 上不激活应用也能拿键盘。
- `OwnScene`、`HideTabsWhenPushed`：iPad/手机上的窗口语义。

### 内容

- 窗口内容始终是 `Surface`；`app.WindowOptions.Content` 为 nil 时由核心创建空 Surface。
- `DevTools`：允许内容打开自己的检查器（`surface.ToggleDevTools`）。
- 其余内容相关设置都在 `surface.Options` 与 `ui` 中，不存在页面、脚本或数据存储选项。

## 2. 窗口创建流程

```text
app.NewWindow(WindowOptions{Content: ...})
  ├─ 计算 platform.WindowOptions（默认尺寸、居中、背景、DIP）
  ├─ backend.NewWindow(opts, &windowHandler{w})
  │    ├─ 创建原生窗口（隐藏）
  │    ├─ 应用几何/样式/父子关系
  │    └─ 创建 Surface
  ├─ w.native = nw
  ├─ 如果 Content != nil：attachContent → ui.Content.AttachContent(conn)
  └─ 显示策略：
       ├─ Hidden：不显示
       ├─ Content：等 NewWindow 返回后的主循环 turn（settleShow）
       └─ 其它：w.Show()
```

对后端的硬性要求：

1. **`NewWindow` 不要自动显示。** 核心负责 `Show`/`ShowInactive`。早显示会破坏 `Hidden` 和首帧防闪烁逻辑。
2. **`Surface()` 必须非 nil。** 核心在窗口创建后立即接线 Surface，nil 视为后端错误。
3. **失败返回 error，不要 panic。** 核心会包装成 `guigo: cannot create window: ...`。
4. **失败路径要清理。** 已经创建的 GTK/NSWindow/HWND、Surface 都要销毁。
5. **不要修改 `opts`。** 核心可能长期持有该指针。

## 3. 显示、隐藏与状态

| 核心调用 | 后端应做 |
| --- | --- |
| `Show()` | 显示并聚焦；不可聚焦窗口退化为 `ShowInactive`。 |
| `ShowInactive()` | 显示但不抢焦点（macOS/Windows 的“后台显示”语义）。 |
| `Hide()` | 隐藏，保留原生对象和页面状态。 |
| `IsVisible()` | `Show` 之后、`Hide` 之前为 true；**最小化的窗口仍然算 visible**。 |
| `Focus()` / `Blur()` | 改变键盘焦点，触发 `Focused`/`Blurred` 回调。 |
| `Minimize()` / `Restore()` | 最小化 / 从最小化恢复；触发 `Minimized`/`Restored`。 |
| `Maximize()` / `Unmaximize()` | 最大化 / 还原；触发 `Maximized`/`Unmaximized`。 |
| `SetFullScreen(true/false)` | 进入/退出全屏；触发 `EnteredFullScreen`/`LeftFullScreen`。 |
| `Center()` | 按当前屏幕工作区居中。 |
| `SetBounds`/`SetContentBounds` | DIP 坐标；`UseContentSize` 影响两者的换算。 |
| `SetIgnoreMouseEvents(true)` | 鼠标穿透；与输入区域（`InputRegionWindow`）叠加时优先。 |
| `SetContentProtection` | 防止截屏/录屏（平台支持时）。 |
| `SetProgressBar` | 任务栏/Dock/启动器进度；`state` 为 `""`/`normal`/`indeterminate`/`paused`/`error`。 |
| `FlashFrame` | 任务栏闪烁/请求注意。 |
| `SetSkipTaskbar`、`SetVisibleOnAllWorkspaces` | 任务栏/工作区行为。 |
| `SetMenu`、`SetAutoHideMenu` | 每窗口菜单（Linux/Windows）；macOS 无操作。 |
| `TitleBar()` | 隐藏标题栏时窗口控件占用的区域；全屏时为 0。 |
| `StartDrag()` | 无边框窗口的拖动区域。 |
| `TitleBarDoubleClicked()` | 双击自定义标题栏：macOS 缩放/最小化，其它平台按约定。 |
| `PlaceFlyout(f, size)` | 重新计算浮出层位置。 |

**状态回调不要自己发明。** 原生状态变化（用户拖动、系统全屏、任务栏还原）必须通过 `WindowHandler` 报告，否则核心的 `Window` 状态会和后端脱节。

## 4. 关闭协议（最容易写错）

窗口关闭有两条路径，语义不同：

### 4.1 用户发起关闭

原生关闭按钮、Cmd+W、系统关窗手势：

```go
func onNativeClose(w *window) {
    if !w.h.ShouldClose() {
        return // 用户/应用阻止了关闭
    }
    w.destroyNative() // 真正销毁
    w.h.Closed()      // 通知核心：原生窗口已不存在
}
```

规则：

- `ShouldClose()` **恰好调用一次**；
- 返回 false 时**不要销毁**，窗口继续存在；
- 返回 true 后才销毁，并在销毁后调用 `Closed()`；
- 不要在 `ShouldClose()` 返回前销毁窗口（应用可能在回调里访问窗口）。

### 4.2 程序发起关闭

`Window.Close()` / `Window.Destroy()`：

- 核心已经触发过 `CloseEvent` 并检查了 `PreventDefault`；
- 因此后端 `Close()` **绝对不能再调用 `ShouldClose()`**，否则 `OnClose` 会触发两次；
- 后端的 `Close()` 就是“销毁并 `h.Closed()`”；
- `Destroy()` 连 `CloseEvent` 都不触发，直接销毁。

### 4.3 `Closed` 的语义

`WindowHandler.Closed()` 表示 **原生窗口已经销毁**。核心在回调里：

- 取消数据拖放；
- 解绑内容（`detachContent`）；
- 从窗口列表移除；
- 递归关闭子窗口；
- 触发 `OnClosed`；
- 如果这是最后一个窗口，触发 `OnWindowAllClosed` 或退出应用。

后端要保证：

- 只在原生窗口真的不可用后调用；
- 同一窗口不要重复调用（核心有防御，但不要依赖）；
- 调用后不要再向该窗口的 handler 发任何事件；
- 子窗口的 `Closed` 由核心递归处理，后端不需要替核心关闭子窗口，但原生父子关系要正确。

## 5. `WindowHandler` 回调一览

所有回调都在主线程。按用途分组：

### 窗口状态

| 回调 | 触发时机 |
| --- | --- |
| `Focused()` / `Blurred()` | 键盘焦点进入/离开窗口。 |
| `Resized()` / `Moved()` | 用户或系统改变了尺寸/位置。 |
| `Minimized()` / `Restored()` | 最小化 / 从最小化恢复。 |
| `Maximized()` / `Unmaximized()` | 最大化 / 还原。 |
| `EnteredFullScreen()` / `LeftFullScreen()` | 进入/退出全屏。 |
| `TitleBarChanged()` | `Window.TitleBar` 变化（全屏、桌面按钮布局变化）。 |

### 菜单

| 回调 | 触发时机 |
| --- | --- |
| `MenuItemClicked(id int)` | 窗口菜单栏或上下文菜单的项被选中；菜单持有焦点时也要报告。 |
| `ShouldClose()` | 用户尝试关闭窗口。 |
| `Closed()` | 原生窗口已销毁。 |

### Surface

| 回调 | 触发时机 |
| --- | --- |
| `SurfaceEvent(ev SurfaceEvent) bool` | 输入、尺寸、可见性、帧、无障碍、拖放等；返回值语义见第 04 章。 |

## 6. 菜单、托盘、对话框

### 菜单

- `Backend.SetApplicationMenu(*Menu)` 接收的是**快照**；核心每次菜单变化都会重新提交整棵树。后端应重建原生菜单，不要试图做增量 diff。
- `MenuItem.ID` 是稳定的；`Backend.UpdateMenuItem(item)` 按 ID 更新标签/勾选/启用状态，不需要重建整个菜单。
- `Backend.PopupMenu(m, w, pos)` 阻塞到菜单关闭；`pos` 相对窗口内容区，nil 表示当前鼠标位置。
- 菜单项的启用/勾选状态来自 `MenuItem` 字段；`MenuItemClicked(id)` 必须回到核心，由核心再分发到应用回调。

### 托盘

- `Backend.NewTray(id string, h TrayHandler)` 创建托盘图标；Linux 需要 `id`，其它平台通过 `Tray.SetID`。
- 托盘不是窗口；它的菜单、点击、双击、右键都通过 `TrayHandler` 回调。
- 托盘浮出层是 `WindowOptions.Flyout` 的窗口，父窗口是托盘锚点。

### 对话框

- `Dialogs.ShowOpenDialog/ShowSaveDialog/ShowMessageBox` 的 `parent` 可能为 nil。
- 回调在主线程**恰好一次**，取消也要回调（路径为空/结果为取消）。
- 有父窗口时，对话框应是原生 sheet/模态子窗口；这会影响 `PopupMenu` 和嵌套循环的行为。

## 7. 本章验收

- [ ] 用户点关闭按钮时 `ShouldClose` 恰好一次；返回 false 窗口不消失。
- [ ] 程序 `Close()` 不触发第二次 `OnClose`。
- [ ] `Closed` 后不再收到该窗口的任何回调。
- [ ] 最小化窗口 `IsVisible` 仍为 true。
- [ ] 用户拖动/最大化/全屏都会触发对应回调。
- [ ] 菜单项点击通过 `MenuItemClicked` 回到核心。
- [ ] `Surface()` 非 nil。
- [ ] 对话框/通知/下载回调恰好一次。

下一章进入自绘窗口的核心：[04 Surface 与 ui](04-surface.md)。
