# 06 媒体、纹理与帧源

平台层把“会动的图像”拆成三层，每层只依赖下一层的窄接口：

```text
ui.Video / ui.Image          应用看到的元素
   ├─ media.Engine           解码、时钟、声音（ui/video 的平台引擎实现）
   └─ imagesrc.Frames        纹理帧源（texture.Texture 等原生模块）
          └─ scene.Image     渲染器真正画的图像
```

- **应用**通常只用 `ui/video.Open*` 和 `texture` 包，不需要实现接口；
- **后端/原生模块**实现 `media.Engine` 或提供 `imagesrc.Frames`；
- `platform/media` 是 `ui.VideoPlayer` 与系统媒体框架之间的契约，不是给普通窗口后端用的。

## 1. 在应用里播放视频

### 1.1 打开

```go
import "github.com/wenfang/guigo/ui/video"

player, err := video.Open("assets/trailer.mp4")     // 文件
player, err := video.OpenURL("https://host/a.m3u8") // URL / HLS
player, err := video.OpenData(trailer)              // 内存，[]byte 在播放期间不能改
```

`Open*` 立即返回，视频在后台加载；在拿到第一帧之前：

- `player.Ready()` 为 false；
- `player.Size()` 为 0×0；
- 内部状态是 `media.Loading`，应用侧用 `Ready()`/`Buffering()` 判断即可。

把播放器放进 `ui.Video` 后，它会在第一次显示时自动播放（除非你先 `Pause`）：

```go
ui.Video(player).
    Fit(ui.Contain).
    Style(s.Width(s.Fill), s.Height(s.Fill))
```

### 1.2 控制

```go
player.Play()
player.Pause()
player.Seek(30 * time.Second)
player.SetVolume(0.6)
player.SetMuted(true)
player.SetLoop(true)
player.SetRate(1.5)

if player.Playing() { /* 正在播放 */ }
if player.Buffering() { /* 等数据 */ }
if player.Ended() { /* 播完 */ }
if err := player.Err(); err != nil { /* 解码/网络错误 */ }
```

`VideoPlayer` 的常用查询：`Duration()`、`Position()`、`Size()`、`Ready()`、`Playing()`、`IsPlaying()`、`Buffering()`、`Ended()`、`Err()`、`Loop()`、`Rate()`、`Volume()`、`Muted()`。`SetRate` 的合法范围由引擎决定，播放器只负责转发。

### 1.3 状态

`media.State` 的取值（引擎契约；应用通过 `VideoPlayer` 的 `Ready()`/`Buffering()`/`Ended()`/`Err()` 间接观察）：

| 状态 | 含义 |
| --- | --- |
| `media.Loading` | 第一帧和尺寸还未知。 |
| `media.Ready` | 有画面，正在播放或暂停。 |
| `media.Buffering` | 流媒体在等数据。 |
| `media.Ended` | 不循环的视频播放结束；设置 `Loop` 后播放器会重新开始。 |
| `media.Failed` | 引擎停止并给出错误；读 `Err()`。 |

应用不要依赖 `State` 的轮询；用 `Bind`/`Watch` 或元素刷新，播放器会在状态变化时让窗口重建。

### 1.4 支持的格式

由系统媒体框架决定：

- 所有平台：MP4/MOV 中的 H.264 + AAC；
- 有对应解码器时：HEVC、VP9、AV1；
- macOS、Windows 和浏览器：HLS（`.m3u8`）；
- 没有媒体框架的系统（无 GStreamer 的 Linux 等）：`video.Open*` 返回 `video.ErrUnsupported`。

没有视频框架时，可以用 Go 解码的 GIF/APNG，再交给 `ui.NewVideoPlayer`：

```go
d, err := ui.NewGIFDecoder(data)   // data 是 []byte；或 ui.NewAPNGDecoder(data)
if err != nil { return err }
player, err := ui.NewVideoPlayer(d)
ui.Video(player)
```

### 1.5 渲染与性能

- 引擎把帧留在 GPU 原生表面（`scene.Surface`）里，播放器直接交给渲染器，通常**不经过 CPU 拷贝**；
- CPU 渲染器、截图或需要像素时，引擎提供 `Picture.RGBA` 回调；
- 视频元素只在窗口需要时取帧（`Frame(t)`），没有独立 UI 线程；
- 播放器在窗口不可见、被遮挡或系统要求减少动态效果时，会暂停**静音**视频；有声音的视频不可见时继续播放；
- 多个窗口显示同一个播放器时共享同一个引擎。

## 2. 实现一个媒体引擎

`ui/video` 每个平台一个文件，提供：

```go
func newEngine(s source) (media.Engine, error)
```

`source` 是包内私有类型（不能从外部包实现引擎）：

```go
type source struct {
    url  string // file:/http:/https: URL
    path string // Open 打开的文件绝对路径（url 是它的 file: URL）
    data []byte // OpenData 的内存，播放期间不变
}
```

### 2.1 `media.Engine` 契约

```go
type Engine interface {
    SetWake(wake func())
    Frame(t time.Time) (f Picture, changed, ok bool)
    Interval() time.Duration
    State() (State, error)
    Size() (w, h int)
    Duration() time.Duration
    Position() time.Duration
    Play()
    Pause()
    Seek(time.Duration)
    SetLoop(bool)
    SetRate(float64)
    SetVolume(float64)
    SetMuted(bool)
    Close() error
}
```

线程规则：

- 除 `Close` 和 `wake` 回调外，所有方法都在**主线程**调用，且一次一个；
- `Close` 只能在其他调用都结束后、从任意 goroutine 调用一次；
- `SetWake` 传入的函数可以从**任意 goroutine**调用，用来请求窗口重建一帧；
- 引擎内部解码/网络线程通过 `wake` 通知主线程，**不要**直接调 UI。

### 2.2 `Frame` 与 `Interval`

```go
pic, changed, ok := engine.Frame(now)
```

- `now` 是单调时钟时间，表示“正在构建的这一帧显示的时刻”；
- `ok=false` 表示还没有画面；
- `changed=true` 表示这是与上次不同的一帧，播放器会更新位图并重绘；
- `pic` 必须保持有效，直到下一次 `Frame` 返回另一帧或引擎 `Close`；
- `Interval()` 返回标称帧间隔（rate=1）；返回 0 表示引擎会自己用 `wake` 在每帧到期时叫醒窗口。非 0 时，播放器按这个间隔安排下一次取帧。

**唤醒规则**（容易踩坑）：

- 第一帧到达、状态改变（Loading→Ready）、seek 落点，必须调用 `wake`；
- `Frame` 内部导致的改变不需要额外 `wake`，播放器取帧后会重新读 `State`；
- `SetWake` 可能在引擎就绪前调用，之后还可能再次调用；传 `nil` 表示停止唤醒。

### 2.3 `Picture` 与 `scene.Surface`

```go
type Picture struct {
    Surface *scene.Surface // 原生表面；CPU 渲染器/截图用它
    W, H    int
    RGBA    func(dst []byte) []byte // 转成预乘 RGBA，dst 足够大时复用
}
```

- 能零拷贝时，把解码器的表面包成 `scene.Surface`（Metal/IOSurface、D3D11 texture、GStreamer buffer 映射等）；
- 必须提供 `RGBA`，供 CPU 渲染器和测试使用；
- `W/H` 是像素尺寸，不是 DIP；
- 不要保留 `Picture` 超过下一次 `Frame`。

### 2.4 状态机

```text
Loading ──第一帧──▶ Ready ⇄ Buffering
   │                  │
   │                  ├─ Play/Pause
   │                  └─ Ended（不循环）
   └─ 错误 ──▶ Failed
```

- `State()` 返回 `(State, error)`；错误只在 `Failed` 时非 nil；
- `Seek` 后保持当前播放/暂停状态；seek 落点帧到达时 `wake`；
- `SetLoop(true)` 后 `Ended` 由播放器处理为重新开始（引擎自身回到 Ready/Play）；
- `Duration()==0` 表示未知或直播流；
- `Position()` 在暂停时也应返回当前 seek 位置。

### 2.5 最小实现骨架

```go
//go:build myos

package video

import (
    "time"

    "github.com/wenfang/guigo/platform/media"
    "github.com/wenfang/guigo/ui/render/scene"
)

type engine struct {
    wake     func()
    state    media.State
    err      error
    playing  bool
    pos      time.Duration
    loop     bool
    rate     float64
    volume   float64
    muted    bool
    size     [2]int
    surf     *scene.Surface
}

func newEngine(s source) (media.Engine, error) {
    e := &engine{state: media.Loading, rate: 1, volume: 1}
    go e.load(s) // 解码/网络线程；完成后 e.ready()
    return e, nil
}

func (e *engine) SetWake(f func()) { e.wake = f }

func (e *engine) ready() {
    e.state = media.Ready
    if e.wake != nil { e.wake() } // 第一帧必须唤醒
}

func (e *engine) Frame(t time.Time) (media.Picture, bool, bool) {
    if e.surf == nil { return media.Picture{}, false, false }
    return media.Picture{Surface: e.surf, W: e.size[0], H: e.size[1], RGBA: e.rgba}, true, true
}

func (e *engine) Interval() time.Duration { return 0 } // 自己 wake
func (e *engine) State() (media.State, error) { return e.state, e.err }
func (e *engine) Size() (int, int) { return e.size[0], e.size[1] }
func (e *engine) Duration() time.Duration { return 0 }
func (e *engine) Position() time.Duration { return e.pos }
func (e *engine) Play()  { e.playing = true; e.sync() }
func (e *engine) Pause() { e.playing = false; e.sync() }
func (e *engine) Seek(d time.Duration) { e.pos = d; e.flush(); e.wake() }
func (e *engine) SetLoop(v bool) { e.loop = v }
func (e *engine) SetRate(v float64) { e.rate = v; e.sync() }
func (e *engine) SetVolume(v float64) { e.volume = v; e.audio() }
func (e *engine) SetMuted(v bool) { e.muted = v; e.audio() }
func (e *engine) Close() error { e.stop(); return nil }

func (e *engine) rgba(dst []byte) []byte { /* 读回表面像素 */ return dst }
```

上面的 `load/ready/sync/flush/audio/stop/rgba` 是平台相关部分，未展开。

### 2.6 接入构建

- 新建 `ui/video/<os>.go`，写上正确的 build tag（如 `//go:build myos`）；
- 提供唯一的 `newEngine(source) (media.Engine, error)`；
- 不支持的系统保留 `other.go` 的 `return nil, ErrUnsupported`；
- 需要动态加载的框架（GStreamer、Media Foundation）在 `newEngine` 里失败时返回可读错误，`video.Open` 会原样带回；
- 不要让 `newEngine` 阻塞等待第一帧：它应该立即返回引擎，加载在后台完成。

### 2.7 后端实现清单

- [ ] `SetWake` 可从任意 goroutine 调用，`nil` 能停止。
- [ ] 第一帧、状态变化、seek 落点都调用 `wake`。
- [ ] `Frame` 主线程调用；返回的 `Picture` 在下一次 `Frame` 前有效。
- [ ] `Interval` 为 0 时自己按帧唤醒；非 0 时给出标称帧间隔。
- [ ] `State` 的错误只在 `Failed` 时非 nil。
- [ ] `Close` 幂等，停止线程、释放表面、不再 `wake`。
- [ ] `Picture.RGBA` 输出预乘 RGBA，尺寸与 `W/H` 一致。
- [ ] 循环、静音、音量、速率、seek 都反映到真实解码器。
- [ ] 不支持的格式让 `Open` 返回错误，而不是播放黑屏。

## 3. 原生纹理

`platform/texture` 让原生模块把 GPU 表面（目前是 macOS 的 `IOSurfaceRef`）直接交给 `ui.Image` 显示，**不经过 CPU**（CPU 渲染器除外）。

### 3.1 基本用法

```go
tex := texture.New() // 还没有帧，尺寸 0×0

ui.Image(tex).
    Fit(ui.Contain).
    Style(s.Width(s.Fill), s.Height(s.Fill))
```

原生模块解出一帧后：

```go
tex.Present(surface) // surface 是 IOSurfaceRef；texture 接管一个引用
```

`Present` 可以从任意线程调用；它会：

- 保留新表面、释放上一张；
- 增加序号，并唤醒正在显示该纹理的窗口；
- 通知下一帧取新图。

布局时 `ui.Image` 用 `tex.Size()`（上一次呈现的像素尺寸）换算 DIP。

### 3.2 生命周期与并发

```go
id := tex.ID()          // 平台侧引用
t := texture.Lookup(id) // 弱引用；已回收返回 nil
```

- `Texture` 由 GC 回收时释放所有表面（包括在途帧的 3 张保留表面）；
- `Frame` 只允许主线程调用；`Present`/`Size` 任意线程；
- 渲染器可能还有在途 GPU 帧在读旧表面，所以纹理保留最近 3 张（`inFlight`）后再释放；
- 一个纹理可以被多个窗口显示，每个窗口用自己的 key 注册 `invalidate`；
- 某个窗口连续 128 次呈现都没有再画该纹理，就自动取消它的 watch（窗口关闭或不再显示）。

### 3.3 自定义 `imagesrc.Frames`

不想用 `texture.Texture` 时，原生模块可以实现 `imagesrc.Frames`：

```go
type Frames interface {
    imagesrc.Source                 // 嵌入 imagesrc.Mark
    Size() (w, h float32)
    Frame(key any, invalidate func()) *scene.Image
}
```

```go
type myFrames struct {
    imagesrc.Mark
    // ...
}

func (f *myFrames) Size() (float32, float32) { return f.w, f.h }

func (f *myFrames) Frame(key any, invalidate func()) *scene.Image {
    // 主线程；返回当前帧的 scene.Image，没有则 nil
    // 保存 invalidate，下一帧到达时调用它
    return f.img
}

func init() { imagesrc.Enable() } // 让 ui 认识 Frames
```

规则：

- `Frame` 主线程调用；`invalidate` 可以从任意 goroutine 调用；
- `key` 是显示它的窗口标识，同一个帧源可能被多个窗口显示；
- `scene.Image` 的 `W/H/Pix` 要真实；GPU 渲染可以用 `Image.GPU` 挂载原生纹理；
- 程序没有创建任何帧源时，`imagesrc.Enable()` 不会被调用，相关代码不会被链接。

### 3.4 纹理实现清单

- [ ] `Present` 接管表面引用，并释放上一张（考虑在途帧，保留 3 张）。
- [ ] `Size` 返回像素尺寸；`ui.Image` 负责 DIP 换算。
- [ ] `Frame` 幂等：同一序号重复调用返回同一 `scene.Image`。
- [ ] watch 的 `invalidate` 不阻塞、可从任意线程调用。
- [ ] 纹理回收时释放全部表面；不要在 `Frame` 返回后继续读写已释放表面。
- [ ] CPU 渲染器路径通过 `scene.Image.Restore` 读回像素，保证截图正确。

## 4. 测试

```bash
go test ./platform/media        # 契约/状态机
go test ./platform/texture      # 表面生命周期（平台相关测试可能跳过）
go test ./platform/imagesrc
go test ./ui/video              # 各平台引擎；无框架时测 ErrUnsupported
go test ./ui -run Video
```

后端/引擎侧建议补：

- 第一帧到达触发一次 `wake`；
- `Frame` 在 `ok=false` 时不产生画面；
- `Seek` 后 `Position` 与下一帧一致；
- `Close` 后不再 `wake`、不再返回帧；
- `Interval=0` 的引擎按自己的节奏唤醒；
- 无媒体框架时 `video.Open` 返回 `ErrUnsupported`（可回退 GIF）；
- 纹理 `Present` 后 `ui.Image` 在下一帧显示新内容，窗口关闭后不再泄漏表面。

下一章：[07 测试与排错](07-testing.md)。
