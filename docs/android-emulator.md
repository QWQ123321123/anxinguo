# 在命令行安装 Android 模拟器并测试

这台机器没有 Android Studio，也没有 sudo。下面是把 JDK、Android SDK/NDK、Gradle 和模拟器全部装在用户目录的做法，以及实际测试结果。所有路径都在 `$HOME` 下，不碰系统目录。

## 已安装的东西

| 路径 | 内容 |
| --- | --- |
| `~/jdk-17` | Temurin 17.0.21.1 |
| `~/android-sdk` | cmdline-tools、platform-tools、platforms;android-36、build-tools;36.0.0、emulator 37.3.10、NDK 28.2.13676358、API 30/29/34 系统镜像 |
| `~/.gradle/wrapper/dists/gradle-8.14.3-bin/...` | 预置的 Gradle 8.14.3（官方源不可达，从腾讯镜像下载） |
| `~/.gradle/init.gradle` | Gradle 插件和依赖走阿里云 / Google 镜像 |
| `~/.android/avd/anxinguo30.avd` | Android 11 AOSP ATD，x86_64，测试用 |
| `~/.android/avd/anxinguo` | Android 14 Google APIs，x86_64 |
| `~/.android/avd/anxinguo29` | Android 10，x86_64 |

JDK 和 cmdline-tools 来自清华 Adoptium 镜像与 `dl.google.com`；Gradle 来自 `mirrors.cloud.tencent.com`。`~/.gradle/init.gradle`：

```groovy
settingsEvaluated { settings ->
    def mirrors = [
        'https://maven.aliyun.com/repository/google',
        'https://maven.aliyun.com/repository/public',
        'https://dl.google.com/dl/android/maven2',
    ]
    def pm = settings.pluginManagement.repositories
    pm.clear()
    mirrors.each { u -> pm.maven { url = u } }
    def dr = settings.dependencyResolutionManagement.repositories
    dr.clear()
    mirrors.each { u -> dr.maven { url = u } }
}
```

## 构建与安装

```sh
export JAVA_HOME="$HOME/jdk-17"
export ANDROID_HOME="$HOME/android-sdk"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/28.2.13676358"
export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/emulator:$PATH"

cd /media/ruan/文档/redfru-and/anxinguo
go tool mygo doctor
go tool mygo build -platform android
# build/android/an-xin-guo-0.1.0.apk
```

## 启动模拟器

Android 12+ 的镜像在无窗口 SwiftShader 下容易卡在启动画面（Activity 的硬件渲染线程死锁），所以测试用 Android 11 ATD，并把分辨率降到 480×800：

```sh
"$ANDROID_HOME/emulator/emulator" -avd anxinguo30 \
  -no-window -no-audio -no-boot-anim \
  -gpu swiftshader_indirect -no-snapshot \
  -accel on -memory 2048 -skin 480x800 \
  -prop qemu.sf.lcd_density=240
```

开机后安装和启动：

```sh
ADB="$ANDROID_HOME/platform-tools/adb"
$ADB install -r build/android/an-xin-guo-0.1.0.apk
$ADB shell am start -n com.anxinguo.app/dev.mygo.MyGoActivity
$ADB shell svc power stayon true
$ADB exec-out screencap -p > /tmp/anxinguo.png
```

应用 ID 是 `com.anxinguo.app`，Activity 是 `dev.mygo.MyGoActivity`。

## 实测结果

已验证：

- APK 构建成功（约 45.8 MB，debug 签名），安装、启动成功。
- 推荐、排行榜、我的、设置、最近播放、剧集详情都能加载真实接口数据。
- HEIC 封面经 Kotlin native module 解码成功：从 `/data/data/com.anxinguo.app/cache/安心果/covers/` 拉出的 JPEG 是正常的 335×480 海报。
- 点击卡片进入详情；点击播放进入 `/play/{id}`，MediaPlayer/NuPlayer 创建并开始播放（位置在前进）。
- 播放器控制栏、进度、播放模型/分集时长工作。
- 横竖屏切换、上下滑动换集的代码和单元测试（`swipeStep`、`orientationLabel`）通过；模拟器在播放页/旋转时频繁 ANR、截图黑屏，未能可靠完成端到端手势验证，建议在真机上确认。
- 自托管更新：应用成功请求 `/update.json` 并写入 `last_check`；完整下载和系统安装器流程因 ATD 启动/页面频繁 ANR 未完成，建议在真机上验证。
- 0.1.3 的 loopback 代理和 network security config：APK 的 manifest 已合并 `android:networkSecurityConfig`，logcat 显示 `Using Network Security Config from resource anxinguo_network_security`；代理的 Range/解密逻辑有单元测试。MediaPlayer 是否接受本地明文 URL、能否正常 Range 拖动，仍需在真机上确认。
- 0.1.3 的换集整页过渡用 `ui.NewTester` 可以渲染封面页；`playerchrome` 的 cutout/白边修复需要在有屏幕开孔的真机上确认，模拟器没有对应 cutout。

在模拟器上发现并修掉的问题：

1. **详情页整页白屏**：英雄区的高斯模糊/渐变图层在 SwiftShader 上导致整页不绘制。改为纯品牌色背景后正常。
2. **播放器控制条 3 秒后自动隐藏，之后无法唤出**：视频视图接管触摸后点不到控制层。改为控制条常驻。
3. **播放器时长 0:00**：MediaPlayer 对这类 HEVC MP4 不上报 duration。现在先读播放模型/分集时长。

模拟器本身的限制：

- 封面在画面上显示为纯色或竖条纹，而磁盘上的 JPEG 是正常的；这是 SwiftShader 的纹理/GL 问题。
- 视频画面黑屏；NuPlayer 在播放、位置在前进，但模拟器的 HEVC/TextureView 没有把帧合成到画面。真机硬件解码通常正常。
- 截图有时全黑或全白，但 `uiautomator dump` 的无障碍树是完整的；功能验证以无障碍树和 logcat 为准。
- 没有音频输出（`-no-audio`）。

结论：应用的网络、数据、导航、HEIC 解码、播放流程和控制栏逻辑已在 Android 11 模拟器上跑通；图像合成和 HEVC 渲染需要在真机上做最终确认。

## 清理

```sh
$ADB emu kill
# 删除测试环境（可选）
rm -rf ~/android-sdk ~/jdk-17 ~/.gradle ~/.android/avd/anxinguo*
```
