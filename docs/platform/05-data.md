# 05 数据、剪贴板与拖放

`platform/transfer` 是剪贴板和拖放共用的数据模型。它刻意不引用任何 Go 对象或平台句柄：跨边界传的是 **格式 + 字节**，因此可以安全地跨 goroutine、跨进程、跨原生所有权。

## 1. 数据模型

```text
Data                 一次传输
 └─ []Item           一个 item 是一份内容
      └─ []Representation   同一内容的不同格式，按偏好排序
           └─ Format + bytes（立即的，或惰性的 provider）
```

```go
text := transfer.NewItem(
    transfer.Bytes(transfer.HTML, []byte("<b>hi</b>")),
    transfer.Bytes(transfer.Text, []byte("hi")),
)
data := transfer.New(text)
```

规则：

- `Data` 不可变；`Items()` 返回切片副本；
- 一个 `Item` 里格式不能重复，`NewItem` 会 panic；
- `Read(format)` 返回字节副本，可从任意 goroutine 调用；
- `Lazy(format, provider)` 的 provider **最多执行一次**，失败结果也会缓存；
- provider 在**主线程**调用，必须尽快返回，不能等待另一个主线程动作；昂贵数据应在 goroutine 里准备好再提供；
- provider panic 会被包成 `ErrProviderPanic`，不会穿透原生回调。

### 常用格式

| 常量 | 值 | 说明 |
| --- | --- | --- |
| `transfer.Text` | `text/plain` | 纯文本。 |
| `transfer.HTML` | `text/html` | HTML。 |
| `transfer.URIList` | `text/uri-list` | URI 列表，CRLF 分隔。 |
| `transfer.FileList` | `application/x-guigo-file-list` | 已知是本地文件的 URI 列表；后端同时映射到系统文件列表格式。 |
| `transfer.PNG` | `image/png` | PNG 字节。 |
| `transfer.Markdown` | `text/markdown` | Markdown（macOS 的 `net.daringfireball.markdown`）。 |
| 自定义 | MIME 字符串 | 例如 `application/json`。 |

格式名不能为空，不能包含 NUL/CR/LF；违规会 panic。

### 协商格式

```go
// 接收方按自己的偏好顺序选择，先于源 item 顺序
f, ok := data.Preferred(transfer.PNG, transfer.HTML, transfer.Text)

// 或者对 Offer（拖放悬停）协商
f, ok := offer.Preferred(transfer.Text, transfer.HTML)
```

`PreferredFormat(offered, preferred...)` 是底层函数：**接收方的偏好顺序优先于源 item 顺序**。

### 辅助构造

```go
transfer.TextData("hello")
transfer.URLData("https://example.com") // URIList + Text
transfer.FileData("/abs/path/a.txt", "/abs/path/b.txt") // 每个文件一个 item
```

`FileData` 只接受绝对路径，不读也不删文件；`Data.Files()` 只返回本地 `file://` 路径，远程 URL 不会变成文件路径。

## 2. 剪贴板

`platform.Clipboard` 的完整契约：

| 方法 | 说明 |
| --- | --- |
| `ReadData(formats []transfer.Format) (transfer.Data, error)` | 读取接受的格式；nil 表示全部。返回的数据**拥有副本**，不依赖原生剪贴板所有者。显式请求缺失格式返回 `transfer.ErrFormat`。 |
| `WriteData(data transfer.Data, concealed bool, released func()) error` | 写入应用拥有的快照；`concealed` 标记为机密（支持标记的剪贴板管理器不会记录）；`released` 在原生 provider 不再需要时**恰好一次**调用；写失败不调用。 |
| `Formats() []transfer.Format` | 当前可读的格式。 |
| `WatchChanges(changed func()) (stop func(), err error)` | 监听变化，不读取数据；`changed`/`stop` 在主线程；同一时刻只允许一个 watch；不支持返回 `ErrUnsupported`。 |
| `Flush() error` | 把拥有的惰性 provider 实体化，并请求系统持久化。 |
| `Close()` | 应用退出时丢弃剩余 provider。 |
| `ReadText`/`WriteText` | 纯文本快捷方式。 |
| `ReadHTML`/`WriteHTML` | HTML 快捷方式。 |
| `ReadImage`/`WriteImage` | PNG 图片快捷方式。 |
| `Clear()` | 清空剪贴板。 |
| `AvailableFormats() []string` | 原生格式名，用于诊断。 |

### 2.1 读取

```go
func readBest() (string, error) {
    data, err := platform.Clipboard().ReadData(nil)
    if err != nil { return "", err }
    if b, err := data.Read(transfer.Text); err == nil {
        return string(b), nil
    }
    return "", transfer.ErrFormat
}
```

注意事项：

- 读取必须**复制**，不能返回指向原生缓冲区的切片；
- 读取期间如果剪贴板所有者变了，返回 `platform.ErrClipboardChanged`，不要混用两次读取的表示；
- 某些桌面（X11 无剪贴板管理器）无法在进程退出后保留内容，`Flush`/持久化会返回 `platform.ErrClipboardPersistence`。

### 2.2 写入与 `released`

```go
data := transfer.New(transfer.NewItem(
    transfer.Bytes(transfer.Text, []byte("hello")),
    transfer.Lazy(transfer.PNG, func() ([]byte, error) {
        return renderPNG(), nil // 主线程，尽快返回
    }),
))

err := platform.Clipboard().WriteData(data, false, func() {
    // 原生不再需要这些字节了；可以释放缓存、关闭文件
})
```

- 传入的 `Data` 必须是**快照**（`data.Snapshot()`），避免源在写入后继续变化；
- `released` 可能很晚才调用（用户粘贴之后），也可能在 `WriteData` 返回前同步调用；
- `released` 只调用一次，包括被下一次写入替换时；
- 写入失败时 `released` 不会被调用，调用方要自己清理。

### 2.3 后端实现清单

- [ ] 格式名与原生格式双向映射；`FileList` 同时注册为系统文件列表格式和 `text/uri-list`。
- [ ] `ReadData` 对每个 item 的每个格式返回独立副本；延迟 provider 在读取时求值。
- [ ] `WriteData` 保存快照；原生 provider 只在该格式被请求时调用；`released` 恰好一次。
- [ ] `concealed` 映射到平台的机密标记（macOS `org.nspasteboard.ConcealedType`，Windows 的 `ExcludeClipboardContentFromMonitorProcessing` 等）。
- [ ] `WatchChanges` 不读取数据；停止函数之后不再回调。
- [ ] `Flush` 实体化惰性数据；`Close` 丢弃剩余 provider。
- [ ] 读取时检测所有者变化，返回 `ErrClipboardChanged`。
- [ ] `AvailableFormats` 返回原生名字（用于调试），`Formats` 返回 `transfer.Format`。

## 3. 拖放源

后端通过 `Surface.StartDataDrag(DragRequest)` 开始原生拖放：

```go
type DragRequest struct {
    Data       transfer.Data
    Operations transfer.Operation // Copy/Move 的位掩码
    Session    string             // 进程内会话 ID
    X, Y       float64            // 起点，DIP，相对 Surface
    Preview    []byte             // 预乘 BGRA，一个像素对应一个 DIP
    Width, Height, HotX, HotY int
    Done       func(transfer.Result)
}
```

### 3.1 生命周期

```text
ui 元素开始拖动
  └─ Conn.StartDataDrag(data, local, opts, x, y)
       └─ app 解析/注册进程内会话，构造 DragRequest
            └─ Surface.StartDataDrag(req)
                 ├─ 原生拖放开始（阻塞或异步）
                 ├─ 悬停期间目标不断查询 Offer
                 ├─ 放置 → Done(Result{Operation: Copy/Move})
                 └─ 取消/无目标 → Done(Result{Canceled: true, ...})
```

规则：

- 后端拿到的 `DragRequest.Done` 在主线程**恰好一次**，包括启动失败、取消、源窗口销毁；
- 应用层 `Window.StartDataDrag` 的同步参数校验失败（窗口已销毁、已有拖放、数据为空等）会直接返回 error，**不启动会话，也不调用 Done**；这两种错误路径要分开处理；
- `Result.Canceled` 表示没有放置；`Result.Escaped` 表示用户按 Escape、调用 `CancelDataDrag` 或源窗口关闭；
- `Result.Operation` 是最终效果；`None` 表示没有放置；
- **Guigo 从不删除文件**；源只有在 `Operation == Move` 且非取消时才应删除/移动原文件；
- `Preview` 在拖放开始时拷贝；`Hotspot` 是图片像素坐标；预览按“一像素 = 一 DIP”显示；
- 支持的效果用 `Operations` 位掩码；目标用 `DropOptions.Operations` 协商；
- 进程内拖放（`local`）由核心注册表解析，后端只需传 `Session`。

### 3.2 效果协商

```go
allowed := transfer.Negotiate(sourceOps, destOps, suggested)
```

- 默认是 Copy；
- 源建议的效果（修饰键）在允许时优先；
- 否则 Copy 先于 Move；
- 都不允许返回 `None`。

### 3.3 取消

`Surface.CancelDataDrag()` 取消本 Surface 拥有的拖放源。取消后仍要调用 `Done`（`Escaped=true`）。

### 3.4 后端实现清单

- [ ] 原生拖放开始前校验 `Data` 非空、`Operations` 非零（0 按 Copy 处理）。
- [ ] 悬停时只提供 `Offer{Formats, Operations, Suggested}`，**不要读字节**。
- [ ] 放置时按目标请求的格式读取，并 `Materialize` 成独立 `Data`。
- [ ] `Done` 恰好一次；源窗口关闭时也要调用（`Escaped=true`）。
- [ ] `Preview` 的 BGRA 预乘、行序、热点正确。
- [ ] 支持进程内会话（`Session` 原样带回）。

## 4. 拖放目标

### 4.1 注册格式

```go
Surface.SetDropFormats([]transfer.Format{
    transfer.FileList, transfer.URIList, transfer.Text, transfer.PNG,
})
```

格式必须在内容 Attach 之后注册；内容变化时可以重新注册。不在列表里的格式，后端不要发 `DataDragOver`。

### 4.2 悬停与放置

```text
原生 drag enter/move
  └─ SurfaceEvent{Kind: DataDragOver, X, Y, Drag: &DataDragEvent{
        Offer: transfer.Offer{Formats, Operations, Suggested},
        Session: "...",
        HasFiles: true,
     }}
       └─ 内容设置 event.Operation / event.Formats
            └─ 后端读取这两个字段决定光标效果与是否接受

原生 drop
  └─ SurfaceEvent{Kind: DataDrop, X, Y, Drag: ...}
       └─ 内容读取 Drag.Data 或自己按 Formats 取字节
```

`DataDragEvent` 字段：

| 字段 | 说明 |
| --- | --- |
| `Offer` | 悬停时的格式/效果/建议，不包含字节。 |
| `Session` | 进程内会话 ID。 |
| `Local` | 核心为本地源解析出的任意值。 |
| `Data` | 放置时可读的数据（核心可能已从本地源解析）。 |
| `Operation` | 内容接受的效果（悬停时写）。 |
| `Formats` | 内容接受的格式（悬停时写）。 |
| `HasFiles` | 是否包含文件。 |
| `Resolved` | 核心是否已替换为进程内数据。 |

规则：

- **悬停时绝不读取字节**；后端只报告 `Offer`；
- 放置时才读取；读到的字节要拷贝进 `Data`，不能依赖原生会话；
- `DataDragLeave` 清除悬停状态；
- 文件拖放用 `FileDragOver`/`FileDrop`，路径在 `Files`；
- 本地拖放优先使用核心解析的 `Data`，避免重复读取原生提供者。

### 4.3 `DropOptions`

```go
type DropOptions struct {
    Formats    []transfer.Format
    Operations transfer.Operation
}
```

至少一个格式匹配；`Formats` 为空表示不接受；`Operations` 为 0 按 Copy 处理。

### 4.4 后端实现清单

- [ ] 进入/移动时发 `DataDragOver`，只带 `Offer`。
- [ ] 内容拒绝（`Operation == None` 或 `Formats` 为空）时显示“禁止”光标。
- [ ] 放置时读取内容接受的格式，构造独立 `Data`。
- [ ] `DataDragLeave` 在离开窗口/取消时发送。
- [ ] 文件拖放与数据拖放不要混用：有文件时优先 `FileDrop`，同时提供 `FileList` 表示。
- [ ] 进程内会话要能解析回原 `Data`（核心会做，后端只需传 `Session`）。

## 5. 完整示例

### 5.1 写剪贴板（文本 + HTML）

```go
func copyRich(text, html string) error {
    data := transfer.New(
        transfer.NewItem(
            transfer.Bytes(transfer.HTML, []byte(html)),
            transfer.Bytes(transfer.Text, []byte(text)),
        ),
    ).Snapshot()

    return platform.Clipboard().WriteData(data, false, func() {
        // 数据已不再被原生剪贴板引用
    })
}
```

### 5.2 读剪贴板（优先 PNG，其次文本）

```go
func pasteBest() ([]byte, string, error) {
    data, err := platform.Clipboard().ReadData(nil)
    if err != nil { return nil, "", err }

    if f, ok := data.Preferred(transfer.PNG, transfer.Text); ok {
        b, err := data.Read(f)
        if err != nil { return nil, "", err }
        if f == transfer.PNG { return b, "", nil }
        return nil, string(b), nil
    }
    return nil, "", transfer.ErrFormat
}
```

### 5.3 开始拖放

```go
func startDrag(w *app.Window, files []string) error {
    data, err := transfer.FileData(files...)
    if err != nil { return err }

    return w.StartDataDrag(data, app.DragOptions{
        Operations: transfer.Copy | transfer.Move,
        Preview:    previewImage,
        Hotspot:    image.Pt(12, 12),
        Done: func(r transfer.Result) {
            if r.Operation == transfer.Move && !r.Canceled {
                // 只有成功 Move 才处理原文件
            }
        },
    })
}
```

### 5.4 接收放置

```go
func (c *dropTarget) event(ev platform.SurfaceEvent) bool {
    switch ev.Kind {
    case platform.DataDragOver:
        if f, ok := ev.Drag.Offer.Preferred(transfer.PNG, transfer.Text); ok {
            ev.Drag.Formats = []transfer.Format{f}
            ev.Drag.Operation = transfer.Copy
            return true
        }
        ev.Drag.Operation = transfer.None
        return false

    case platform.DataDrop:
        b, err := ev.Drag.Data.Read(transfer.Text)
        if err != nil { return false }
        c.insert(string(b))
        return true
    }
    return false
}
```

## 6. 测试

`platform/transfer` 有单元测试，覆盖格式协商、惰性 provider、panic 隔离、文件 URL 解析。跑：

```bash
go test ./platform/transfer
```

后端侧建议补：

- 剪贴板写入后立即读取（文本/HTML/PNG）；
- 惰性 provider 只执行一次；失败缓存；
- `released` 在替换/退出时恰好一次；
- 拖放源取消/无目标/成功三种 `Done`；
- 文件路径（含空格、非 ASCII、Windows 盘符）；
- 拖放目标在悬停时不读取字节（用会 panic 的 provider 验证）。

下一章：[06 媒体与纹理](06-media-texture.md)。
