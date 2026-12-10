# 04 Surface 与 ui

`Surface` 是 Guigo 自绘 UI 的核心：窗口提供一块“画布”，`ui` 在上面画，后端负责把画好的像素/纹理显示出来，并把输入事件送回去。这一章既写给后端的 `Surface` 实现者，也写给在 `ui`/`app` 里消费它的人。

## 1. 角色分工

```text
app（宿主）                          ui（内容）
   │                                  │
   │ 创建窗口                          │
   ├─ backend.NewWindow ──► Surface   │
   │                                  │
   │ 组装 surface.Conn（宿主侧字段）   │
   └─ Content.AttachContent(conn) ───►│ 读取 conn，设置内容侧钩子
                                      │
   Surface.RequestFrame ◄─────────────┤ 需要一帧
   SurfaceEvent(SurfaceFrame) ───────►│ 构建场景
   PresentPixels / DMABUF ◄───────────┤ 呈现
```

`platform/surface.Conn` 是这条连接的结构体：

- **宿主（`app`/后端）负责填充**：`Surface`、`Window`、`Clipboard`、`Menus`、`StartDrag`、`TitleBarDoubleClicked`、`OpenURL`、`Invalidate`、`Post`、`PostMain`、`IsMainThread`、`Ready`、`PopupMenu`、`ContentSize`、`FitWidth`、`Fit` 等。
- **内容（`ui`）负责设置**：`Changed`、`Handle`、`Event`、`ThemeChanged`、`TitleBarChanged`、`ActiveChanged`、`LocaleChanged`、`Capture`、`ToggleDevTools`、`Detach`、`Escape`、`StartDataDrag`/`CancelDataDrag`、`ContentCorners`、`Preferences` 等。

两边的约定：

- `AttachContent` 在主线程调用，**只调用一次**；
- 之后所有 `Conn` 字段都由主线程读写（`Invalidate`、`Post` 除外，它们可从任意 goroutine 调用）；
- 窗口关闭时调用 `Detach` 一次，之后内容不再收到事件。

## 2. `Surface` 必选接口

| 方法 | 实现要点 |
| --- | --- |
| `Native() SurfaceNative` | 返回 GPU 渲染器需要的原生对象（HWND/View/Layer/Widget/DMABUF/Canvas/ANativeWindow）。CPU 渲染可以返回零值。 |
| `Size() (w, h, scale float64)` | 绘制区尺寸（DIP）和“一个 DIP 多少设备像素”。必须与窗口实际内容区一致。 |
| `RequestFrame()` | 请求下一帧；多次请求在下一帧到来前合并。可从任意 goroutine 调用（`ui` 的 `Invalidate` 会走这里）。 |
| `RefreshRate() float64` | 显示器刷新率，未知返回 0。用于动画节流。 |
| `PresentPixels(pix []byte, stride, width, height int)` | 显示 CPU 画好的帧：**预乘 BGRA**，每行 `stride` 字节，`width×height` 设备像素。只在处理 `SurfaceFrame` 时调用。 |
| `SetCursor(c Cursor)` | 设置指针形状（箭头、文本、手型、缩放、调整大小等）。 |
| `SetTextInput(t TextInputState)` | 打开/关闭输入法，告诉它光标位置和周围文本。 |
| `UpdateAccessibility(tree *AccessTree)` | 把内容的元素树交给无障碍桥。 |
| `StartDataDrag(DragRequest)` | 开始一次原生拖放。 |
| `CancelDataDrag()` | 取消本 Surface 拥有的拖放源。 |
| `SetDropFormats([]transfer.Format)` | 注册内容能接收的拖放格式。 |

### 2.1 尺寸与像素

`ui` 用 `platform.FramePixels(width, height, scale)` 计算帧的像素尺寸：

```go
func FramePixels(width, height, scale float32) (int, int) {
    return int(math.Ceil(float64(width * scale))), int(math.Ceil(float64(height * scale)))
}
```

**后端必须使用同一个函数**（或完全相同的取整规则）来决定 `PresentPixels` 的 `width/height`，否则会出现“帧尺寸和显示尺寸差 1 像素”，`ui` 会反复重画。分数缩放下 `float32` 与 `float64` 的取整差异是真实存在的，不要自己写 `int(w*scale)`。

`stride` 是**字节数**，通常等于 `width*4`，但可以更大（行对齐）。`pix` 的长度至少 `stride*height`。

### 2.2 像素格式

`PresentPixels` 的帧是：

- **预乘 alpha**（premultiplied）；
- **BGRA** 顺序（Windows 的 `DXGI_FORMAT_B8G8R8A8_UNORM`、macOS 的 `kCGBitmapByteOrder32Little | kCGImageAlphaPremultipliedFirst`、GTK 的 `CAIRO_FORMAT_ARGB32` 在小端机器上的内存布局）；
- 行优先，向下；
- `width/height` 是设备像素，不是 DIP。

如果平台的位图格式不同（例如 RGBA、非预乘），后端必须转换，**不要让 `ui` 适配平台**。

### 2.3 缓冲区所有权

`pix` 只在 `PresentPixels` 调用期间有效；`ui` 会复用缓冲区。后端必须：

- 拷贝到自己的位图/纹理，或
- 在调用返回前完成 GPU 上传，或
- 使用 `DMABUF`/平台纹理这类明确转移所有权的路径。

不要保存 `pix` 的切片头跨帧使用。

## 3. 帧循环

### 3.1 基本循环

```text
ui: 需要重绘
  └─ Surface.RequestFrame()
       └─ 后端: 记录 pending；在下一个可绘制时机（刷新/ WM_PAINT / GTK draw）
            └─ WindowHandler.SurfaceEvent(SurfaceEvent{Kind: SurfaceFrame})
                 └─ ui: 构建场景
                      ├─ 有变化 → PresentPixels / PresentDamage / DMABUF
                      └─ 无变化 → 不呈现
```

关键点：

- `RequestFrame` 不是“立刻画”，而是“尽快画”；
- 多次 `RequestFrame` 在 `SurfaceFrame` 到来前**合并为一次**；
- `SurfaceFrame` 必须在主线程发送；
- `PresentPixels` 只在 `SurfaceFrame` 处理期间调用，后端可以据此认为“当前在帧内”；
- 如果窗口不可见/被遮挡，仍要处理 `RequestFrame`（可以延迟到可见时再发帧），但不能永久丢弃请求。

### 3.2 节奏与 `Paced`

- 普通 Surface：`SurfaceFrame` 可以在任意时机发；`ui` 画完就呈现。
- 实现了 `PacedSurface` 的 Surface：`SurfaceFrame` 的 `Paced=true`，表示这一帧可以等到显示器能接收时再画；`ui` 可能返回 `true` 表示“这一帧我稍后画”，后端不应把它当成“已呈现”。
- `PacedSurface.FrameNow()`：立即补发一个 `SurfaceFrame`，用于 `ui` 把延后的帧画出来。
- 实现了 `RefreshSurface` 的 Surface（Windows）：`PresentPixels` 立即上屏，`RequestFrame` 也立即来；`ui` 会在另一个 goroutine 等 `AwaitRefresh()`，以对齐刷新。
- 实现 `ImmediateFrameSurface` 只是标记“`RequestFrame` 立即发帧”，不要求 `RefreshSurface`。

**选择建议：**

| 平台行为 | 实现 |
| --- | --- |
| 帧由合成器/显示刷新驱动（macOS、Linux GTK4、Android） | `PacedSurface`（+ 可选 `FrameRateSurface`） |
| `PresentPixels` 立即上屏，但需要等刷新 | `RefreshSurface`（含 `PacedSurface`）+ `ImmediateFrameSurface` |
| 只能阻塞式画（老式 GTK3） | 只实现必选接口，按 `RequestFrame` 立即发帧 |
| 请求跨线程延迟大（Android） | 额外实现 `FrameAheadSurface` |

### 3.3 可见性、首帧与遮挡

| 接口/事件 | 用途 |
| --- | --- |
| `OccludableSurface.Occluded()` + `SurfaceShown/SurfaceHidden` | 窗口被完全遮挡时停止动画；重新可见时恢复。 |
| `FirstFrameSurface.FirstFrame()` | 内容呈现了第一帧；隐藏窗口据此决定何时显示，避免白屏。 |
| `BackgroundSurface.SetBackground(Color)` | 帧还没覆盖新尺寸时，窗口先画这个颜色（Windows 拉伸时避免黑边）。 |
| `IdleSurface.Idle()` | 一段时间没有帧，后端可以回收绘制内存。 |
| `SurfaceRenew` | GPU 原生对象换了（Windows 合成、Android SurfaceView），内容要重建渲染器。 |

`ui` 在 `AttachContent` 后会请求首帧；后端应保证：

1. 首帧在窗口显示前或显示时能画出来；
2. 隐藏窗口也能处理 `RequestFrame`（`FirstFrameSurface` 的注释明确说隐藏窗口的首帧不会被系统 paint 触发）；
3. 窗口尺寸变化时先更新 `Size()`，再发 `SurfaceResize`，随后发 `SurfaceFrame`。

## 4. 输入事件

所有坐标都是 **DIP，相对 Surface 左上角**。`SurfaceEvent` 的 `Time` 字段用单调时钟（如果平台提供）。所有事件在主线程发送。

### 4.1 指针

| Kind | 字段 | 说明 |
| --- | --- | --- |
| `PointerMove` | `X,Y`、`Pointer`、`Pressure` | 鼠标/触摸板/笔/手指移动。 |
| `PointerDown` | `Button`（0 左/1 右/2 中）、`Clicks` | 按下；`Clicks` 按系统双击设置计数。 |
| `PointerUp` | `Button`、`Clicks`（可 0） | 释放；`Canceled=true` 表示手指被系统夺走，不触发点击。 |
| `PointerCancel` | — | 系统结束按压但没有释放；之后不会再有对应的 `PointerUp`。 |
| `PointerLeave` | — | 指针离开 Surface。 |
| `PointerScroll` | `DX,DY`、`Precise`、`Momentum`、`Swipe` | `DY>0` 表示视图向内容下方移动（等同于把滚动条滑块向下拖）。 |
| `PointerZoom` | `Scale` | 双指缩放；2 表示放大一倍。 |
| `TouchDown/Move/Up/Cancel` | `ID`、`Pressure`、`Width/Height` | 触摸屏手指；与指针事件**并行**发送，不替代它们。 |

规则：

- 按下后丢失鼠标捕获/被菜单抢走释放 → 发 `PointerCancel`，不要伪造 `PointerUp`；
- `PointerCancel` 时 `ui` 会放弃未提交的操作；
- 触摸屏的 `Touch*` 与派生的 `Pointer*` 都要发；`ui` 只在元素显式请求触摸时使用 `Touch*`；
- `DragRegionAt` / `SurfaceScrollsAt` 是查询事件，返回内容是否会在该点拖动窗口/滚动，不改变状态。

### 4.2 键盘

| Kind | 字段 | 说明 |
| --- | --- | --- |
| `KeyPressed` / `KeyReleased` | `Key`、`Mods`、`Repeat`、`Code`、`PhysicalKey` | 逻辑键；`Repeat` 是自动重复。 |
| `RawKeyPressed` / `RawKeyReleased` | `Code`、`PhysicalKey`、`Mods` | 按物理位置报告的键（修饰键、锁定键、布局不产生的键）。 |
| `ModifiersChanged` | `Mods` | 修饰键单独按下/释放。 |
| `TextInput` | `Text` | 输入法提交的文本。 |
| `TextComposition` | `Text`、`Caret`、`Replace/From/To` | 输入法组合中；空 `Text` 表示结束组合。 |
| `SurfaceCommand` | `Text` | 编辑/格式命令：`copy`、`cut`、`paste`、`pasteAndMatchStyle`、`selectAll`、`undo`、`redo`、`delete`、`bold`、`italic`、`underline`、`strikethrough`、`alignLeft`、`alignCenter`、`alignRight`。 |
| `SurfaceCommandEnabled` | `Text` | 查询命令当前是否可用，菜单据此启用项。 |

返回值语义（`WindowHandler.SurfaceEvent` 的 bool）：

| 事件 | 返回 true 的含义 |
| --- | --- |
| `KeyPressed` | 内容自己处理了这个键，系统不要再处理（例如 Alt 不要打开菜单）。 |
| `RawKeyPressed` / `RawKeyReleased` | 内容吃掉了这个物理键，系统不再继续。 |
| `TextComposition` | 内容接管了组合，输入法应放弃。 |
| `PointerScroll` | 内容滚动或处理器消费了；`Swipe` 时表示内容横向消费了。 |
| `FileDragOver` / `FileDrop` | 内容在该位置接收文件。 |
| `SurfaceCommandEnabled` | 命令会生效。 |
| 其它 | 忽略返回值（返回 false 即可）。 |

键盘事件必须同时提供：

- `Key`（逻辑键，受布局影响）；
- `PhysicalKey`（ANSI US 位置）；
- `Code`（物理位置，区分左右修饰键）；
- `Mods`（Ctrl/Alt/Shift/Meta/CapsLock 等）。

只提供其中一个会让快捷键、输入法和 `ui` 的文本编辑至少有一处坏掉。

### 4.3 焦点、可见性与无障碍

| Kind | 说明 |
| --- | --- |
| `SurfaceFocus` / `SurfaceBlur` | Surface 获得/失去键盘焦点。 |
| `SurfaceShown` / `SurfaceHidden` | 遮挡状态变化（配合 `OccludableSurface`）。 |
| `AccessibilityOn` | 无障碍技术开始查询：内容立即调用 `UpdateAccessibility`，之后每帧都调用。 |
| `AccessAction` | 无障碍动作：`ID` 是元素，`Action` 是动作，`Text` 是 `AccessSetValue` 的新值。 |
| `SurfaceLowMemory` | 系统内存紧张，内容释放可重建的缓存。 |
| `SurfaceBackGesture` | Android 预测式返回：`Text` 为 `"started"`/`"progress"`/`"cancelled"`，`Scale` 是进度。 |
| `SurfaceScrollToTop` | iOS 状态栏点击，内容滚回顶部。 |
| `SurfaceStackPopped` | 系统导航栈弹回，`To` 是保留的屏数。 |

### 4.4 文件拖放与数据拖放

- 文件拖放：`FileDragOver` → `FileDrop`（或 `FileDragLeave`）；`Files` 是绝对路径。返回值表示内容是否接收。
- 数据拖放：`DataDragOver` → `DataDrop`（或 `DataDragLeave`）；`Drag *DataDragEvent` 携带格式/数据。
- `SetDropFormats` 注册内容能接收的格式；不注册的格式不要发 `DataDragOver`。
- 详见 [05 数据、剪贴板与拖放](05-data.md)。

## 5. 可选能力接口

`ui` 通过类型断言探测这些接口。**只实现平台真正能做好的。**

| 接口 | 关键方法 | 用途 / 实现条件 |
| --- | --- | --- |
| `DamageSurface` | `PresentDamage(pix, stride, w, h, damage)` | 只上传变化区域（Linux GTK4）。 |
| `OccludableSurface` | `Occluded() bool` | 完全遮挡时停止动画。 |
| `WideGamutSurface` | `WideGamut() bool` | 屏幕支持 P3 等广色域（macOS）。 |
| `PacedSurface` | `FrameNow()` | 帧跟随显示刷新。 |
| `RefreshSurface` | `AwaitRefresh()` | 内存帧立即上屏，内容等下一次刷新；在**非主线程**调用。 |
| `FrameRateSurface` | `SetFrameRate(fps)` | ProMotion 等可变刷新率。 |
| `FrameAheadSurface` | `FrameAhead() bool` | 请求跨线程延迟大（Android），提前一帧请求。 |
| `ImmediateFrameSurface` | `FramesAtOnce()` | 标记 `RequestFrame` 立即发帧（Windows）。 |
| `MaximizeButtonSurface` | `SetMaximizeButton(RectF)` | 内容自绘最大化按钮，让系统 Snap Layouts 生效（Windows）。 |
| `InsetSurface` | `Insets() Insets` | 系统栏/刘海/键盘覆盖边缘（手机）。 |
| `TouchSurface` | `Haptic`、`ShowEditMenu`、`ShowMagnifier`、`SetBackAvailable` | 触摸系统的额外能力。 |
| `StackSurface` | `CanStack`、`StackMoves`、`SetStack`、`StackShown` | 手机系统导航栈。 |
| `TitleScrollSurface` | `TitleScrolls`、`SetTitleScroll` | iOS 大标题随滚动收起。 |
| `KeyCaptureSurface` | `CaptureKeys(on)` | 快捷键录制器优先拿到所有键。 |
| `BackgroundSurface` | `SetBackground(Color)` | 窗口拉伸时先画背景色。 |
| `FirstFrameSurface` | `FirstFrame()` | 首帧呈现通知，避免白屏。 |
| `MaterialSurface` | `ShowsMaterial() bool` | 窗口材质透过透明帧显示。 |
| `GlassSurface` | `NativeGlassSupported`、`PlaceGlass` | macOS 26 玻璃效果。 |
| `IdleSurface` | `Idle()` | 空闲时回收绘制内存。 |
| `DMABUFPresenter` | `DMABUFFormats`、`PresentDMABUF` | GPU 帧以 DMA-BUF 零拷贝呈现（Linux GTK4）。 |

### 5.1 `PacedSurface` 与 `RefreshSurface` 的关系

- `PacedSurface` 表示“帧按刷新节奏来”，`FrameNow` 是补帧。
- `RefreshSurface` 在语义上是 `PacedSurface` 的加强版：文档注释称其为“a PacedSurface whose frames drawn in memory show at once”；Go 接口本身不内嵌它，因此后端要**同时实现 `PacedSurface` 和 `RefreshSurface`**，`ui` 会分别做类型断言。`PresentPixels` 立即上屏，但 `ui` 要等下一次刷新才继续；`AwaitRefresh` 在独立 goroutine 调用，不能阻塞主线程。
- Windows 同时实现 `RefreshSurface` + `ImmediateFrameSurface` + `BackgroundSurface` + `FirstFrameSurface`，这是它避免闪烁/黑边的组合。

## 6. 无障碍

```go
// 后端在初始化时设置；不设置表示不支持
platform.EnableAccessibility = func() { /* 建立原生桥 */ }
```

流程：

1. 无障碍技术连接 → 后端发送 `SurfaceEvent{Kind: AccessibilityOn}`；
2. `ui` 立即调用 `Surface.UpdateAccessibility(tree)`；
3. 之后每帧都调用；
4. 用户触发动作 → 后端发送 `SurfaceEvent{Kind: AccessAction, ID, Action, Text}`。

`AccessTree` 的要点：

- `Nodes` 按树序排列，父节点在子节点之前；
- `Parent` 是父节点在 `Nodes` 中的下标，根为 -1；
- `ID` 跨帧稳定；
- `Bounds` 是 DIP、相对 Surface；
- `Role`、`Label`、`Value`、`States`、`Actions`、`Min/Max/Now`、`SelStart/SelEnd`、`RowCount/ColCount` 等映射到原生无障碍属性；
- `Focus` 是当前焦点元素 ID；
- `Announcements` 是“稍后朗读”，`Alerts` 是“立即打断朗读”。

后端应把 `AccessTree` 转成平台的树（`NSAccessibilityElement`、`IAccessible`、`AT-SPI`、ARIA DOM），不要在每帧重建整棵树；用 `ID` 做增量更新。`UpdateAccessibility` 的指针只在调用期间有效，需要保留就深拷贝。

## 7. 光标、文本输入与窗口拖动

### 光标

`SetCursor` 的取值覆盖：默认箭头、文本、手型、十字、禁止、调整大小（水平/垂直/对角线）、缩放、移动、等待、帮助。后端把它们映射到原生 cursor；未知值退回默认箭头。

### 文本输入

`SetTextInput(TextInputState)`：

```go
type TextInputState struct {
    Active bool
    Caret  RectF   // DIP，相对 Surface
    Text   string  // 光标周围的文本
    Start, End int // 选区（rune）
    // ……输入法需要的其它字段
}
```

后端要做：

- `Active=true` 时让原生输入法连接，设置光标矩形（`setMarkedText`/`SetCaretPos`/`gtk_im_context_set_cursor_location`）；
- `Active=false` 时断开；
- 输入法提交的文本通过 `TextInput` 发回，组合通过 `TextComposition`；
- 不要自己过滤/转换文本，`ui` 会处理 rune 与选区。

### 窗口拖动

无边框窗口的拖动区域：内容在 `Conn.StartDrag` 里调用后端提供的拖动；后端收到后调用原生 `performWindowDragWithEvent`/`gtk_window_begin_move_drag`/`SendMessage(WM_NCLBUTTONDOWN, HTCAPTION)`。双击拖动区域走 `TitleBarDoubleClicked`。

## 8. `ui` 消费侧：`surface.Conn`

如果你在 `ui` 里写新的 `Content`，需要知道：

| 字段 | 谁设置 | 用途 |
| --- | --- | --- |
| `Invalidate` | 宿主 | 请求一帧，任意 goroutine 安全。 |
| `Changed` | 内容 | 应用状态变化后“重建并重画”，而不是只重绘。 |
| `Post` | 宿主 | 在主线程尽快执行 fn，窗口关闭后丢弃。 |
| `Handle` | 内容 | 在主线程以内容上下文执行事件处理器，批量写信号。 |
| `PostMain` | 宿主 | 不依赖窗口的主线程任务；应用退出后返回 false。 |
| `IsMainThread` | 宿主 | 判断当前线程。 |
| `Ready` | 宿主 | 内容呈现了第一帧。 |
| `Event` | 内容 | 接收 `SurfaceEvent`。 |
| `Capture` | 内容 | 把当前内容渲染成预乘 RGBA（截图/自动化）。 |
| `Detach` | 内容 | 窗口关闭时清理。 |
| `StartDataDrag` | 内容 | 把 UI 元素接到核心的进程内拖放注册表。 |
| `PopupMenu` | 宿主 | 在 (x,y) 显示上下文菜单。 |
| `ContentSize`/`FitWidth`/`Fit` | 宿主 | 内容自适应窗口大小。 |
| `TitleBar`/`TitleBarChanged` | 宿主 | 隐藏标题栏的控件区域。 |
| `Active`/`ActiveChanged` | 宿主 | 窗口是否按活动状态绘制。 |
| `Locale`/`Region`/`RightToLeft`/`LocaleChanged` | 宿主 | 语言与方向。 |
| `IsDark`/`Preferences`/`ThemeChanged` | 宿主 | 深色模式与桌面偏好。 |
| `UIFont`/`FontRendering` | 宿主 | Linux 的字体设置。 |
| `Menus`/`MenuShortcuts` | 宿主 | 快捷键录制器检查菜单冲突。 |
| `DevTools`/`ToggleDevTools` | 宿主 | 开发者工具。 |
| `OpenURL` | 宿主 | 默认浏览器打开链接。 |
| `Escape` | 内容 | 未被元素处理的 Escape（关闭浮出层/Android 返回）。 |
| `StartDrag`/`TitleBarDoubleClicked` | 内容 | 窗口拖动。 |
| `ContentCorners` | 内容 | 帧的圆角半径。 |

**注意 `Invalidate` 与 `Changed` 的区别：**

- `Invalidate`：只请求重画当前场景；
- `Changed`：应用状态变了，先重建再重画；
- 在非主线程修改应用状态后，必须走 `Window.Update`/`Changed`，不能直接改 UI 状态。

## 9. 最小实现与验收

先做到“能画、能点、能打字、能退出”，再补能力：

- [ ] `Size()` 在窗口 resize 后立即更新；`SurfaceResize` 后跟一帧。
- [ ] `RequestFrame` 合并请求；隐藏窗口也能处理首帧。
- [ ] `PresentPixels` 的 `width/height` 用 `platform.FramePixels` 计算。
- [ ] 像素是预乘 BGRA；`pix` 不跨帧持有。
- [ ] 鼠标移动/按下/释放/滚轮/离开都能到达 `ui`。
- [ ] 键盘同时提供 `Key`、`PhysicalKey`、`Code`、`Mods`。
- [ ] 输入法能组合、提交、取消；`SetTextInput` 光标位置正确。
- [ ] 用户关闭窗口走 `ShouldClose`，程序关闭不重复触发。
- [ ] 无障碍：`AccessibilityOn` 后每帧 `UpdateAccessibility`，`AccessAction` 能执行。
- [ ] 拖放：`SetDropFormats` 后能收到 `DataDragOver`/`DataDrop`。
- [ ] 实现了的可选接口都符合语义（尤其 `RefreshSurface.AwaitRefresh` 不在主线程调用）。

### 调试技巧

| 现象 | 先查 |
| --- | --- |
| 画面不动 | `RequestFrame` 是否合并后没有再次触发；`SurfaceFrame` 是否在主线程发。 |
| 画面模糊/错位 | `Size().scale` 与 `FramePixels` 是否一致；`PresentPixels` 是否把 DIP 当像素。 |
| 画面颜色反了 | 是否把 BGRA 当 RGBA；alpha 是否预乘。 |
| 点击位置偏移 | 坐标是否减去了窗口边框/标题栏；是否用了屏幕坐标。 |
| 输入法不弹 | `SetTextInput` 是否在焦点变化时更新；`Caret` 是否为 Surface 坐标。 |
| 窗口白屏 | 首帧是否在显示前画出；`FirstFrameSurface.FirstFrame` 是否调用。 |
| 拖放没反应 | `SetDropFormats` 是否在内容 Attach 后调用；格式字符串是否与源匹配。 |

下一章：[05 数据、剪贴板与拖放](05-data.md)。
