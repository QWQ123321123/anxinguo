# 架构

这份文档讲安心果的代码怎么组织、各部分怎么配合，以及 Android 版和开心果（macOS）在哪些地方做了不同的取舍。

## 总览

```mermaid
flowchart LR
    subgraph App[安心果进程]
        UI[原生 UI<br>view*.go] <--> State[app 状态<br>主线程]
        State --> Data[data.go<br>分页加载]
        State --> Play[play.go<br>播放流程]
        State --> Covers[covers.go]
        State --> Store[store.go<br>history / favorites / blocked]
        State --> Danmaku[danmaku.go<br>读取与轨道]
        Play --> Proxy[proxy.go<br>本地 Range 解密]
        Proxy --> CENC[internal/cenc<br>按区间解密]
        Covers --> HEIC[internal/heic<br>Kotlin native module]
        Player[videoplayer<br>MediaPlayer] -- http://127.0.0.1 --> Proxy
    end
    Data -- openhongguo SDK --> API[(红果接口)]
    Play -- openhongguo SDK --> API
    Covers -- HEIC --> CDN[(封面 CDN)]
    Proxy -- 按 Range 取流 --> CDN2[(视频 CDN)]
    Store --> Disk[(应用私有目录)]
    Covers --> Cache[(缓存目录)]
```

界面上只有一个窗口。首页、剧场、搜索、我的、详情、设置和播放都是主窗口里的 `ui.Router` 页面；底部悬浮 Dock 只在首页、剧场和我的显示，进入 `/play/{id}` 时再隐藏系统栏，返回时恢复。Router 让页面滑动/淡入切换。视频用 MyGo 的 `videoplayer` 插件播放，底层是 Android 的 `MediaPlayer`；没有网页。播放器读的是进程内 `127.0.0.1` 上的随机端口，由 `proxy.go` 把 CENC 的 Range 解成明文后转发。

## 代码地图

| 文件 | 负责什么 |
| --- | --- |
| `main.go` | `app` 结构体、启动、主窗口、生命周期 |
| `view.go` | 外壳、Dock 显示规则、页面主题、列表卡片、排行榜/新剧/热搜的通用 body |
| `view_redesign.go` | 「灯下剧场」首页、悬浮 Dock、编辑精选、海报卡、纸色页头 |
| `view_theater.go` | 剧场：深色刊头、热播榜特写与编号榜单、新剧/热搜分段 |
| `view_mine.go` | 我的：渐变身份卡、继续观看、历史/收藏/已看完片单 |
| `view_search.go` | 搜索页：顶部输入框、搜索历史、热搜与双列结果 |
| `theme.go` | 暖纸/夜色两套主题与设计色板 |
| `view_series.go` | 剧集详情：海报、播放/收藏/想看、选季、选集 |
| `view_player.go` | 播放页：原生播放器、上下控制栏、弹幕层、上下滑换集的整页过渡 |
| `view_settings.go` | 收藏、最近播放、已屏蔽、设置 |
| `data.go` | `feed` 分页、各页 fetcher、季的编号和排序、首页缓存 |
| `play.go` | 解析播放模型、建立 CENC layout、注册代理流、预取、播放状态、进度记录 |
| `proxy.go` | 只监听 `127.0.0.1` 的 HTTP 服务：校验 Host/随机前缀，按 Range 从 CDN 取流、解密、转发 |
| `covers.go` | 封面下载、HEIC 解码、磁盘缓存、内存回收 |
| `danmaku.go` | 弹幕读取、清理、去重、轨道分配、原生绘制 |
| `store.go` | 把一个列表存成 JSON：后台写入、原子替换、退出前刷盘 |
| `history.go` | 观看记录 |
| `favorites.go` | 收藏 |
| `blocked.go` | 屏蔽列表 |
| `search_history.go` | 最近搜索：去重、上限 10、清空，保存在本机 |
| `signer.go` | SDK 客户端、内置签名 ⇄ 自部署签名服务 |
| `update.go` | 自托管更新：清单、版本比较、下载、SHA-256、更新弹窗、自动检查 |
| `internal/appupdate` | Kotlin native module：versionCode、安装权限、系统安装器 |
| `internal/playerchrome` | Kotlin native module：播放页把窗口/根视图涂黑、开孔区画满、系统栏透明 |
| `internal/cenc` | 把 CENC 加密的 MP4 按字节区间还原成明文（改编自开心果，MIT） |
| `internal/heic` | Kotlin native module：用 Android `ImageDecoder` 解码 HEIC 并转 JPEG |
| `screens_test.go` | 用 `ui.NewTester` 离屏渲染页面截图（`AX_SCREENSHOTS` 开启） |

## 线程模型

**`app` 里的一切都只属于主线程。** 这是整个代码库最重要的一条约定。

- 视图函数（`a.view` 及其调用的一切）在主线程运行，可以直接读写 `app` 的字段。
- 网络、解密、读写磁盘放在 goroutine 里，做完用 `a.update(...)` 把结果交回主线程并触发重绘；`updatePlayer` 只是它的别名，因为播放页也在主窗口里。
- 视图会为一个事件重建好几次。视图代码里不能有无条件的副作用；加载要先检查 `loading`、`started` 等标记，重复调用只发一次请求。
- goroutine 里不捕获 `*ui.Context` 或任何 `ui.Element`。
- `a.futures`、`a.prepares`、`a.sources`、`a.player`、`a.danmaku`、`a.feeds` 等 map 都只在主线程读写。`prepare` 的 goroutine 只解析播放模型和 layout，再通过 `proxy.add`（自带锁）注册流；结果用 `a.update` 写回 `a.sources`。

`store` 是唯一自带 goroutine 的持久化部件：列表本身属于主线程，`store` 只接收快照去写盘。

## 列表：`feed`

推荐、排行榜、新剧、搜索、收藏都是同一种东西：一个 `feed`，配一个 `fetcher`。

- `fetcher(ctx, cursor)` 返回一页卡片和下一页游标。网格滚到距末尾两行时调用 `loadMore`。
- 卡片按 ID 去重；一页没有新卡片就视为到底，避免重复页导致无限请求。
- 失败后自动重试，间隔 2、4、8、16 秒；之后显示「重试」。
- 推荐页第一页缓存在 `cacheDir/home.json`；启动先显示缓存（`stale=true`），新数据到了排在前面、缓存排在后面，网格只增不减。
- 收藏页没有 fetcher，卡片直接来自 `favorites.cards()`；收藏变动时 `favorites.rev` 加一，页面据此重建网格，并保留滚动位置。
- 屏蔽靠 `blocked.rev` 做缓存失效；`visibleCards` 只在版本变化时重新过滤一遍。

## 播放

一集的生命周期：

1. **进入播放页**（`play.go`）：`a.play(seriesID, n, start)` 创建（或复用）`playerState`，把它放到 `a.player`，然后 `Push`（或 `Replace`）到 `/play/{seriesID}`；页面从 `a.player` 读状态。
2. **解析**：`a.resolve(ep)` 通过 SDK 取这一集的播放模型（`ResolvePlayback`）。正在播的时候会预取下一集；同一个分集的并发请求共享一个 `future`；CDN 地址一分钟内过期的模型会重新取。
3. **选流**：`pb.Select("")` 选最高分辨率/码率；HLS、DASH、音视频分离的流直接报「暂不支持这种视频格式」。加密的流再向 SDK 要内容密钥。
4. **建流**（`a.prepare` → `a.prepareStream`）：
   - 取前 64 KB，`cenc.Open` 解析 `moov`、样本表、IV 和子样本，得到 `Layout`；`cenc.Open` 需要的其他区间会按需再向 CDN 要；
   - 主地址失败自动换备用地址；探测失败的地址会被换到前面；
   - `a.proxy.add(urls, total, layout)` 注册一条流，返回带随机 token 的本地 URL 和 token；
   - 结果写进 `a.sources`：CDN 签名到期前 30 秒内（没有过期信息时 45 秒内）重播、切到预取过的下一集，直接用已有的本地 URL。
5. **播放**：`videoplayer.New(window, src, AutoPlay)` 把本地代理 URL 交给 MediaPlayer；`OnState` 每 250ms 把位置、时长、宽高、播放/结束/错误交回来；`seek`、`rate`、`pause` 通过插件调用。视频上方铺一层垂直拖拽区：上滑下一集、下滑上一集，短滑按速度判断。拖动时整页随手指移动，下面露出下一集/上一集的封面页；越过阈值后 `AnimateTo` 把当前页滑出、封面页滑入，新流加载期间封面页留在原位，连上后再换成视频。控制条随位移淡出。播放器不上报时长（这类 HEVC MP4 在模拟器上就是 0）时，先用分集/播放模型的时长兜底。
6. **代理转发**（`proxy.go`）：MediaPlayer 发来 `Range: bytes=a-b` 时，代理向 CDN 请求同一区间，按绝对偏移 `layout.Decrypt(chunk, pos)`，边读边以 `206` 写回；没有 Range 就返回整个文件。请求断开时 CDN 请求随 context 取消。代理只保留最近 12 条流的注册（当前集和预取），实际不占视频大小的内存。
7. **回报**：进度每 3 秒写入 history；`ended` 时自动下一集或下一季；`error` 时显示原因和「重试」。
8. **预取**：开播后 `prefetchNext` 解析下一集并 `proxy.add`，但不下载媒体数据；切集时省掉解析和 `moov`，直接从同一代理读。

`internal/cenc` 的关键是**解密不改变任何字节的位置**：样本原地解密，标记加密的盒子改名成同样长度的明文盒子（`encv` → `hvc1`、`sinf` → `free` 等）。所以明文文件的任意区间就是密文文件同一区间解密后的结果，代理可以按播放器要的任意 Range 解密，不需要整集文件，也不需要第二遍。

和开心果的区别：

| | 开心果（macOS） | 安心果（Android） |
| --- | --- | --- |
| 传输 | 本地 `127.0.0.1` HTTP 代理，边下边解 | 同样：本地 `127.0.0.1` 代理，按 Range 边下边解 |
| 播放器 | WebView 的 `<video>` | `videoplayer`（MediaPlayer） |
| 起播 | 解析完 `moov` 即播 | 解析完 `moov` 即播 |
| 明文策略 | 无限制 | network security config 只放行 `127.0.0.1` / `localhost` |

Android 上需要额外处理的是明文 HTTP：targetSdk 28+ 默认禁止 cleartext。`internal/appupdate` 的 Kotlin 模块在 manifest 里合并 `android:networkSecurityConfig`，`res/xml/anxinguo_network_security.xml` 只给 loopback 开 `cleartextTrafficPermitted`，其他域名仍然只能 HTTPS。这样不用全局打开 `usesCleartextTraffic`，也不影响 SDK、封面和更新请求。

代理的代价是本地多一次转发和解密，并且播放期间依赖 CDN Range 和签名 URL 的有效期；它换来的是起播只等 `moov` 和首段，拖动时只取目标区间。

## 封面

封面 CDN 只给 HEIC，Go 标准库解不了。`internal/heic` 是一个 MyGo native module：

- Go 侧声明 `Decoder.DecodeJPEG(data, maxSide)`；
- Kotlin 侧用 `ImageDecoder`（API 28+）解码 HEIC，按 `maxSide` 缩放，编码成 JPEG 返回；
- 个别机型 `ImageDecoder` 没有 HEIF 解码器，退回 `BitmapFactory`；
- 没有 native module 的平台（桌面预览）`NewDecoder` 返回 `errors.ErrUnsupported`，封面显示占位。

`covers.go` 把 JPEG 存到 `cacheDir/covers/<sha1>.jpg`，缓存键是去掉 query 的 URL（签名参数每次都变）；1 分钟没出现在任何一帧里的封面从内存释放；失败封面 1 分钟内不重试。

## 弹幕

`danmaku.go` 一次把整集的弹幕读完：SDK 按 30 秒一段下发，客户端沿 `Cursor`/`EndMS` 翻页，最多 200 页，按服务端 ID 和「同一句话 20 秒内」去重。清理包括表情代码转 emoji、控制字符/方向控制符去掉、超过 40 字截断。

轨道分配在 `assignLanes`：按出现时间排序，每条线找一个「上一句已经完全进场，且自己不会追上上一句」的轨道；找不到就丢弃，避免叠字。播放时 `drawDanmaku` 用 `ui.Painter.RichText` 把当前应显示的线画在视频上方，位置由 `position` 和 8 秒飞行时间算出来；视频暂停时位置不动，倍速时随播放位置变化，拖动后自然从新位置继续。绘制时 `AnimationFrameRate(30)` 让画面持续刷新；弹幕开关存在数据目录的 `danmaku-off` 标记里。

## 自动更新

安心果用自托管 APK 更新，不依赖应用商店或额外 SDK：

1. 启动 10 秒后、之后每天最多一次，读取构建时写入的更新清单地址；
2. 清单的 `versionCode` 大于系统里的版本时弹窗，显示版本和说明；
3. 用户点「安装更新」后下载 APK，边下边算 SHA-256，校验通过才保留；
4. 通过 `internal/appupdate` 的 Kotlin module 检查「安装未知应用」，再用 FileProvider + `ACTION_VIEW` 打开系统安装器；
5. 用户在系统安装器确认；Android 校验 APK 签名后覆盖安装，数据保留。

`last_check`、`skipped_version` 和清单地址存在 `updater.json`。清单地址默认空，在设置页填写；正式发版可以用 `defaultUpdateURL` 固定。更新只对侧载 APK 有意义；上架 Google Play 时应改用 Play In-App Updates，不要自行安装 APK。

## 本地数据

| 文件 | 内容 | 写入方 |
| --- | --- | --- |
| `history.json` | 观看记录，最近的在前，最多 200 部 | `history` |
| `favorites.json` | 收藏，最近收藏的在前 | `favorites` |
| `blocked.json` | 屏蔽的短剧 | `blocklist` |
| `device.json` | SDK 注册的匿名设备 | openhongguo |
| `device-signer.json` | 使用签名服务时另注册的匿名设备 | openhongguo |
| `signer.json` | 签名服务地址和 token，权限 0600 | `signer.go` |
| `updater.json` | 上次检查时间、跳过的版本；开发时也可放清单地址 | `update.go` |
| `danmaku-off` | 关掉弹幕后留下的标记 | `danmaku.go` |
| `home.json` | 推荐页第一页 | `data.go` |
| `covers/` | 封面 JPEG | `covers.go` |

`history`、`favorites`、`blocked` 都建在 `store` 上：

- 主线程改完列表调用 `put`，`store` 复制一份快照交给后台 goroutine。还没来得及写的旧快照直接丢弃，只写最新的。
- 写入先写 `.tmp` 再 `rename`，中途崩溃也不会留下半个文件。
- 文件不存在或读不出来时当作空列表，应用照常打开。
- 应用退出时（`mygo.App.OnQuit`）调用 `flush`，等待最后一次写入落盘。

字段一旦发布就要保持兼容：新增字段用 `omitempty`，不要改已有字段的 JSON 名。

## Android 相关

- `mygo.json`：`minSdk 28`，`adaptiveIcon` 和 `splash` 用夜色深绿 `#0F1712`；应用 ID `com.anxinguo.app`。
- 权限：MyGo 默认的 `INTERNET`、`ACCESS_NETWORK_STATE`、`POST_NOTIFICATIONS`，加上自托管更新用的 `REQUEST_INSTALL_PACKAGES`；没有存储、相机等权限。
- 明文网络：`internal/appupdate/kotlin/src/main/AndroidManifest.xml` 合并 `android:networkSecurityConfig`，对应 `res/xml/anxinguo_network_security.xml` 只允许 `127.0.0.1` 和 `localhost`；应用的其他请求仍然只能 HTTPS。
- 屏幕方向：主界面锁定竖屏；进入播放页允许旋转（`OrientationAny`），顶部「横屏 / 竖屏」按钮强制切换，离开播放页恢复竖屏。
- 背景：`mygo.Power.OnSuspend` 暂停播放；`App.OnMemoryWarning` 释放封面内存。
- 播放是主窗口里的 `/play/{id}` 页面，不是单独的窗口：这样不会出现 `Window.Push` 带来的系统 Material 工具栏。Android 返回键由 `ui.Router` 处理，回到打开播放器的那一页。
- 系统栏：进入播放页时 `mygo.SystemBars.SetHidden(true)`，离开时恢复。`internal/playerchrome` 同时把窗口、decor 和根视图涂黑，`layoutInDisplayCutoutMode` 设为 `shortEdges`，系统栏透明并关闭对比蒙层；MyGo 仍按 cutout/系统栏 inset 给控件留安全距离。`playerSafeEdges` 再用 Overlay 把 `SafeArea` 的四条 inset 条涂黑，挡在画面之上，所以即使某些机型的 SurfaceView 在 padding 区显示白色，横屏左侧/竖屏顶部也不会露白。
- HEIC：`android.adaptiveIcon` 和 native module 都要求至少 Android 9；更低版本不在支持范围。
- 更新是自托管 APK：设置页填写清单地址；没有菜单项，也没有 Play In-App Updates。上架商店时由商店更新。

## 测试

```sh
go test ./...            # 全部测试，不需要网络和窗口
go test -race ./...      # 改了跨 goroutine 的状态时跑
go tool mygo vet .       # MyGo 的检查：元素生命周期、goroutine 捕获
```

- **视图测试**用 `ui.NewTester` 在内存里渲染整个窗口，可以点击、输入、推进时间，再检查显示的文字。`main_test.go` 的 `testApp` 造了一个不联网的 `app`。
- **`internal/cenc`** 有独立的区间一致性测试；设置 `CENC_SAMPLE` 和 `CENC_KEY` 可以对真实样本做整文件/随机切片比对。
- **`update_test.go`** 覆盖版本号解析、清单校验、APK 下载和 SHA-256；更新安装本身需要在真机上确认系统安装器。
- **截图**：`AX_SCREENSHOTS=/tmp/shots go test -run TestScreens` 把各页面渲染成 PNG，用于检查布局；不设变量时跳过。
- **端到端**：MyGo 支持 `-tags e2e` 的自动化 socket；本仓库暂未接入。
- **模拟器**：命令行安装 SDK/NDK/模拟器的步骤和实测结果见 [android-emulator.md](android-emulator.md)。

## 已知限制

- 只支持单文件 MP4；DASH/HLS、音视频分离的流不支持。
- 需要登录才能看的集数不能播放，应用不提供登录。
- 只支持 `cenc`（AES-CTR），不支持 `cbcs`。
- HEIC 解码和 HEVC 播放都依赖设备系统组件；缺失时封面占位、视频报错。
- 没有下载管理：只在播放时预取下一集的解析结果（本地代理注册），不缓存整集视频；播放期间需要 CDN 的 Range 持续可用。
- 签名校验可能随时变化；内置签名失效时可部署 openhongguo-signer，通过 `signer.json` 配置地址和 token（设置页不展示）。
