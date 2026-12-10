# platform：原生平台层

`platform` 是 Guigo 中 **Go 代码与操作系统原生能力之间唯一的接缝**。它本身不实现任何 GUI：所有窗口、输入、剪贴板、菜单、媒体播放最终都由 `app/internal/` 下的平台后端完成，`platform` 只规定这些后端必须提供什么、核心可以依赖什么。

因此这个目录的“使用说明”有两类读者：

| 你要做的事 | 先读 |
| --- | --- |
| 给 `ui` 写一个新的渲染/窗口后端 | [01 架构与线程模型](01-architecture.md) → [04 Surface](04-surface.md) |
| 为一个新系统移植整个运行时 | [01](01-architecture.md) → [02 实现 Backend](02-backend.md) → [03 Window](03-window.md) → [04](04-surface.md) |
| 在 `ui`/`app` 里消费 Surface、拖放、视频或纹理 | [01](01-architecture.md) → [04](04-surface.md) → [05 数据](05-data.md) → [06 媒体与纹理](06-media-texture.md) |
| 排查“窗口不刷新 / 主线程死锁 / 剪贴板为空” | [07 测试与陷阱](07-testing.md) |

## 文档目录

- [01 架构与线程模型](01-architecture.md)：分层、包职责、Surface 窗口、主线程规则、应用生命周期。
- [02 实现一个 Backend](02-backend.md)：构建标签、`Backend` 各方法的实现要点、`Signal/Dispatch/Step/Wake`、能力桩、退出协议。
- [03 Window](03-window.md)：`WindowOptions`、窗口创建/显示/关闭协议、`WindowHandler` 事件、菜单。
- [04 Surface 与 ui](04-surface.md)：帧循环、`PresentPixels` 像素格式、输入事件、可选能力接口、无障碍与文本输入。
- [05 数据、剪贴板与拖放](05-data.md)：`transfer.Data`、格式协商、剪贴板快照、拖放源与放置目标。
- [06 媒体与纹理](06-media-texture.md)：`media.Engine`、播放器接线、`imagesrc`/`texture`。
- [07 测试、调试与移植清单](07-testing.md)：常用命令、逐项验收表、常见错误原文。

## 五分钟串起来

应用启动时，控制流是这样的：

```text
app.Run
  └─ Backend.Init(handler, opts)          保存回调，初始化原生框架
  └─ Backend.Run()                        进入原生事件循环
       └─ handler.Ready()                 只在启动完成后调用一次
            └─ app.WhenReady 里的 NewWindow
                 └─ Backend.NewWindow(opts, windowHandler)
                      └─ 创建 Surface
                           └─ ui.Content.AttachContent(&surface.Conn{...})
```

窗口画起来之后，帧循环是这样的：

```text
ui 需要一帧
  └─ Surface.RequestFrame()
       └─ 后端在下一个可绘制时机
            └─ WindowHandler.SurfaceEvent(SurfaceEvent{Kind: SurfaceFrame})
                 └─ ui 构建场景
                      ├─ 软件渲染 → Surface.PresentPixels / PresentDamage
                      └─ GPU 渲染 → DMABUF 或平台纹理呈现
```

**记住三句话，后面所有章节都是它们的展开：**

1. **`platform` 不做事，只定义契约**；`app/internal/<os>` 才是原生实现。
2. **除极少数明确标注的方法，所有方法和回调都在主线程**；跨线程一律走 `Signal`/`Dispatch` 或 `Post`。
3. **窗口只有一种内容：`platform.Surface`**，由 `ui` 在 GPU 上自绘；后端不创建也不嵌入网页视图。

## 这个代码树的现状

`app.WindowOptions.Content` 是唯一的窗口内容入口，所有窗口都创建 `Surface`。仓库中不存在网页视图、页面契约或 WebView 运行时依赖；移植后端只需要实现 `Surface`。

## 约定

- 文中的 `platform.X` 都指 `github.com/wenfang/guigo/platform` 包中的导出名；`app/internal/...` 指具体后端实现。
- 代码片段是**伪代码/骨架**，省略了各系统的绑定细节；方法签名与 `platform` 源码一致，可直接对照。
- 行号会随提交漂移，引用文件时以文件路径和方法名为准。
