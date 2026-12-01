# 安心果

<p align="center">
  <img src="resources/icon.png" width="120" height="120" alt="安心果">
</p>

<p align="center">
  <b>无广告、不烧心</b><br>
  红果短剧的 Android 原生客户端
</p>

安心果是一个用 Go 写的 Android 短剧客户端：界面由 [MyGo](https://github.com/egoist/mygo) 在 GPU 上原生绘制，不套网页；数据来自 [openhongguo](https://github.com/beilunyang/openhongguo) SDK；视频由应用内的本地代理边下载边解密，再交给系统播放器，不依赖 ffmpeg。

它借鉴了 [开心果](https://github.com/kadaliao/kaixinguo)（macOS 版）的若干设计，并针对 Android 的网络策略、播放器和 HEIC 图片做了不同的实现。

> 仅用于学习和研究，与红果短剧及其运营方无关。内容版权归原权利人所有。

## 功能

- **首页**：日期问候、搜索入口、本周编辑精选、正在热映双列海报墙；卡片带 TOP 名次、热度与观看进度
- **剧场**：热播榜（按类型和榜单）、新剧上线（前后两周的日历）、热搜榜；深色刊物式布局，榜首特写 + 编号榜单
- **我的**：本机身份卡、继续观看、历史 / 收藏 / 已看完三段片单；历史可按全部 / 已看完 / 未看完筛选
- **搜索**：从首页或剧场顶部进入；同一部剧的各季按顺序排好；最近 10 次搜索保存在本机，点一下就能重搜
- **收藏**：剧集页收藏，或在列表里长按卡片；「我的」页进入收藏
- **想看 / 最近播放**：记住每集看到第几秒；最近播放可按「想看 / 正在看 / 已看完」筛选；一点接着看
- **连播**：一集放完自动下一集，一季看完接下一季
- **选集**：长剧每 100 集一段，多季的剧一键切换
- **播放器**：原生播放器、进度拖动、±10 秒、0.5×–2× 倍速、上一集/下一集
- **边下边播**：应用内本地代理按播放器请求的 Range 向 CDN 取流并解密，起播只等 `moov` 和第一段，不再先下载整集
- **横竖屏**：播放页顶部「横屏 / 竖屏」一键切换，也可以跟着手机传感器转；离开播放页回到竖屏
- **滑动换集**：在画面上向上滑看下一集，向下滑看上一集；页面跟着手指走，松手后整页滑出，下一集封面先接住画面，等流就绪后再交给视频
- **弹幕**：播放时其他观众的弹幕从画面上方飞过，随视频暂停、倍速和跳转；同一句「+1」短时间内只出现一次；可开关并记住
- **秒开**：推荐页和封面缓存在本机，下次打开先显示
- **屏蔽**：列表里长按「屏蔽这部剧」，重启后仍然生效，可在设置里解除
- **签名容灾**：可填自己部署的 openhongguo-signer；内置签名取不到播放地址时改用它
- **自托管更新**：构建时写入 OSS 清单地址，APK 托管在 GitHub Releases；启动/每日检查，下载校验 SHA-256 后交给系统安装器，用户确认安装
- 两套「灯下剧场」主题：首页和「我的」用暖纸色，剧场、详情和播放器用夜色；主界面竖屏，播放页可横屏

## 截图

截图由 `ui.NewTester` 离屏渲染；封面和视频画面是占位，用于展示布局、控制栏和弹幕。

| 首页 | 剧场 | 我的 |
| :---: | :---: | :---: |
| ![首页](docs/screenshots/discover.png) | ![剧场](docs/screenshots/theater.png) | ![我的](docs/screenshots/mine.png) |
| **搜索** | **搜索历史** | **收藏** |
| ![搜索](docs/screenshots/search.png) | ![搜索历史](docs/screenshots/search-history.png) | ![收藏](docs/screenshots/favorites.png) |
| **剧集详情** | **播放器** | **设置** |
| ![剧集详情](docs/screenshots/series.png) | ![播放器](docs/screenshots/player.png) | ![设置](docs/screenshots/settings.png) |

完整设计稿和可交互原型在 [原型/安心果-ui-redesign.html](原型/安心果-ui-redesign.html)。

## 从源码构建

需要：

- Go 1.27.3 或更高（以 [go.mod](go.mod) 为准）
- Android Studio，含 Android SDK（compileSdk 36）、NDK 和 JDK 17
- 设置 `ANDROID_HOME` / `ANDROID_NDK_HOME` / `JAVA_HOME`，或让它们待在默认位置

先检查工具链：

```sh
go tool mygo doctor
```

开发（模拟器或 adb 连上的真机）：

```sh
go tool mygo dev -platform android
```

打包：

```sh
go tool mygo build -platform android
# build/android/<slug>-<version>.apk 和 .aab
go tool mygo build -platform android/arm64   # 只打一个 ABI
```

发布签名在 `mygo.json` 的 `android` 段配置：

```json
{
  "android": {
    "minSdk": 28,
    "keystore": "upload.jks",
    "keyAlias": "upload"
  }
}
```

密码从环境变量读取：

```sh
export MYGO_ANDROID_KEYSTORE_PASSWORD=...
export MYGO_ANDROID_KEY_PASSWORD=...
```

不配 keystore 时会用 debug key 签名，Google Play 不接受。

没有 Android Studio 时，可以按 [docs/android-emulator.md](docs/android-emulator.md) 用命令行 SDK + ATD 模拟器安装和测试。自托管更新的清单格式、发版和签名步骤见 [docs/updates.md](docs/updates.md)。

### 桌面预览

同一份代码也能在桌面上跑，用来调界面：

```sh
go tool mygo dev
```

桌面没有 `videoplayer` 原生插件，点播放会提示「桌面预览不支持视频播放」；桌面也没有 Android 的 HEIC 解码器，封面显示占位。布局、列表、搜索、收藏、历史都可以正常预览。

### 测试

```sh
go test ./...          # 单元测试和视图测试，不需要网络和窗口
go test -race ./...    # 改了跨 goroutine 的状态时跑
go tool mygo vet .     # MyGo 的元素生命周期和 goroutine 检查
```

生成页面截图：

```sh
AX_SCREENSHOTS=/tmp/anxinguo-shots go test -run TestScreens
```

## 实现概要

完整的模块图、线程模型和播放链路见 [docs/architecture.md](docs/architecture.md)。一句话版本：

1. **UI**：`ui` + `ui/mobile` 原生控件，单窗口 + `ui.Router`，底部悬浮 Dock（首页 / 剧场 / 我的），搜索是页顶入口。首页和「我的」是暖纸色，剧场、详情和播放器是夜色；页面切换用 Router 的滑动/淡入过渡。页面状态全部属于主线程，后台工作通过 `Window.Update` 交回。
2. **数据**：`feed` + `fetcher` 分页；卡片按 ID 去重；失败按 2/4/8/16 秒退避；推荐首页缓存到磁盘，启动先显示缓存。
3. **播放**：`ResolvePlayback` 解析 → 选最高质量的单文件 MP4 → 取 CENC 密钥 → 读前 64 KB 由 `cenc.Open` 解析 `moov` → 注册到 `127.0.0.1` 的本地代理 → `videoplayer`（Android MediaPlayer）播放代理 URL。播放器每请求一段 Range，代理就向 CDN 取同一段、原地解密、转发；下一集在后台按同样方式预取。
4. **CENC**：`internal/cenc` 在**不改变任何字节位置**的前提下把加密 MP4 变成明文 MP4（样本原地 AES-CTR 解密，加密标记 box 改成等长的明文 box），所以明文的任意区间就是密文同一区间解密后的结果，可以边取边解、任意 seek。
5. **封面**：CDN 只给 HEIC。Android 上通过 Kotlin native module 调 `ImageDecoder` 解码并转成 JPEG，磁盘缓存；没有解码器时显示占位。
6. **弹幕**：整集按窗口读完，清理、去重、分配轨道；播放时用 `ui.Painter` 在视频上方原生绘制，时钟跟随 `videoplayer` 的播放位置。
7. **本地数据**：`store` 泛型快照 + 后台写 JSON + 临时文件 rename；历史和收藏最多 200 部。

### 本地解密代理

开心果在 macOS 上起一个 `127.0.0.1` 的 HTTP 服务，边下载边解密，让 WebView 的 `<video>` 直接播放。安心果从 0.1.3 起也用同样的思路，但播放器仍是 Android 的 MediaPlayer：

- 应用启动时在随机端口起一个只监听 `127.0.0.1` 的 HTTP 服务，路径里带一段随机前缀，并校验 `Host`，其他 App 猜不到。
- 解析出一集的流后，用前 64 KB 和 `moov` 建好 `cenc.Layout`，把 CDN 地址、文件大小和 layout 注册成一条流，得到一个本地 URL。
- MediaPlayer 要 `bytes=a-b` 时，代理向 CDN 发同样的 Range，把读到的字节按绝对偏移解密，再以 `206 Partial Content` 转发；播放器缓冲区满了，代理就停；播放器断开，CDN 请求也取消。
- 起播只需要 `moov` 和第一段媒体数据，不再等整集；拖动、倍速、连播仍由 MediaPlayer 负责。整个过程中不生成整集文件。
- Android 9+ 默认禁止明文 HTTP。`internal/appupdate` 的 Kotlin 模块合并进一份 network security config，只允许 `127.0.0.1` 和 `localhost` 明文，其他域名仍强制 HTTPS；不用全局 `usesCleartextTraffic`。

代价是本地多一次转发和解密，并且播放期间依赖 CDN 的 Range 和签名 URL 有效期；这比等整集下载完再起播快得多，单集越长、网络越慢，差距越明显。

## 数据与隐私

观看记录、收藏、屏蔽和缓存只保存在应用私有目录，不上传。匿名设备信息由 openhongguo SDK 注册并保存。想清空数据：设置里清理缓存，或在系统设置里清除应用数据。

调试日志：

```sh
# mygo dev 的终端里会显示 Go 的日志
adb logcat | grep -iE "mygo|proxy:"   # 原生侧和本地代理的日志
```

SDK 的请求日志在环境里设置 `AX_DEBUG=1` 后输出；桌面预览直接在终端里加前缀即可，Android 上可通过 `mygo dev` 的环境传递。

## 已知限制

- 只支持单文件 MP4；DASH/HLS 和音视频分离的流会提示「暂不支持这种视频格式」。
- 需要登录才能看的集数不能播放；应用不提供登录。
- 只支持 `cenc`（AES-CTR）方案，不支持 `cbcs`。
- 本地代理依赖视频 CDN 支持 `Range`，且播放期间签名 URL 不能过期；CDN 拒绝 Range 时无法播放。
- 本地代理只在 `127.0.0.1` 上提供明文 HTTP，已用 network security config 限定范围；如果把代理端口或 URL 暴露给其他 App，等于把明文流交给它。
- HEIC 封面依赖 Android 9+ 的系统 HEIF 解码器；个别机型没有时显示占位。
- HEVC 播放取决于设备解码器；缺少时会显示播放失败。
- 自托管更新需要在构建时配置清单地址；阿里云 OSS 默认域名禁止公开分发 APK，所以 APK 放在 GitHub Releases，清单放在 OSS。上架应用商店时由商店负责更新。
- 主界面竖屏；播放页可以横屏，横屏视频在竖屏下会上下留黑边。
- 软件渲染的模拟器（SwiftShader）可能出现封面纯色、视频黑屏或页面不重绘；这是模拟器的 GL/HEVC 限制。Android 12+ 镜像还可能卡启动画面，建议用 Android 11 ATD 或真机，详见 [模拟器测试](docs/android-emulator.md)。
- 签名校验随时可能被红果收紧；内置签名失效时可部署签名服务临时恢复。

## 致谢

- [开心果](https://github.com/kadaliao/kaixinguo)：设计、`internal/cenc`、feed/存储/签名容灾等实现的重要参考（MIT）
- [openhongguo](https://github.com/beilunyang/openhongguo)：红果短剧 Go SDK（Apache-2.0）
- [MyGo](https://github.com/egoist/mygo)：原生 UI 框架和 Android 打包工具（MIT）

## 许可证

[MIT](LICENSE)。第三方来源和版权见 [NOTICE](NOTICE)。

## 免责声明

本项目仅供学习和研究，与红果短剧及其运营方无关，不提供任何内容，也不绕过付费或登录。请遵守 openhongguo 的免责声明；内容版权归原权利人所有。
