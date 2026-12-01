# 自托管自动更新

安心果从 0.1.1 起支持自托管的 APK 更新。它不依赖应用商店，也不需要额外的更新 SDK：

1. 应用从 HTTPS 读取一份 `update.json`；
2. `versionCode` 比当前大时弹窗显示版本号和更新说明；
3. 用户点「安装更新」后下载 APK，校验 SHA-256；
4. 检查「安装未知应用」权限，然后交给 Android 系统安装器；
5. 用户在系统安装器里确认，安装完成后新版本启动，旧数据保留。

**构建时写死**：`update.go` 的 `defaultUpdateURL` 在编译时注入；设置页只保留「检查更新」，不再显示或编辑地址。地址为空时更新功能关闭，按钮会提示这个版本没有配置更新服务。

## 发布端

### 1. 打包

```sh
# 1. 修改 mygo.json 的 version，例如 0.2.2；versionCode 由 MyGo 按
#    major*10000 + minor*100 + patch 自动计算
export MYGO_ANDROID_KEYSTORE_PASSWORD=...
export MYGO_ANDROID_KEY_PASSWORD=...
export ANXINGUO_UPDATE_URL='https://<bucket>.<region>.aliyuncs.com/anxinguo/update.json'
GOFLAGS="-ldflags=-X=anxinguo.defaultUpdateURL=$ANXINGUO_UPDATE_URL" \
  go tool mygo build -platform android

# 2. 生成哈希
shasum -a 256 build/android/an-xin-guo-0.2.2.apk
```

正式更新必须使用固定的 release keystore；debug key 每台机器不同，无法覆盖安装。签名密钥的生成和保管见 README 的构建章节。

### 2. 写清单

上传 APK 后，在同一个 HTTPS 目录放 `update.json`：

```json
{
  "version": "0.2.2",
  "versionCode": 202,
  "url": "https://dl.example.com/anxinguo/an-xin-guo-0.2.2.apk",
  "sha256": "eefb974a45e847f3660c4e8d69de707b340ca0ac0e95254efff5008b87d29c1c",
  "notes": "新增自托管更新、横竖屏切换和滑动换集。"
}
```

- `versionCode` 必须大于已安装版本；应用会拒绝降级和相同版本。
- `sha256` 是 APK 的 SHA-256；下载后校验，不匹配就不安装。
- `notes` 会显示在更新弹窗里。
- 清单和 APK 都应使用 HTTPS；应用也允许 http 便于本地测试，但正式环境请用 HTTPS。

## 应用侧行为

- 启动 10 秒后检查一次，之后每天最多一次；从后台回来时也会检查。
- 只检查一次清单；`last_check`、`skipped_version` 和清单地址存到应用私有目录的 `updater.json`。
- 有新版本时弹窗；「稍后」关闭，「跳过此版本」以后不再自动提示这个版本。
- 「安装更新」先下载/校验，再调用 Kotlin native module：
  - `VersionCode()` 读系统里的 versionCode；
  - `CanInstall()` 检查「安装未知应用」权限；
  - `OpenSettings()` 打开该系统设置页；
  - `Install(path)` 通过 FileProvider 和 `ACTION_VIEW` 打开系统安装器。
- 安装由用户确认；应用不能静默安装。安装成功后系统会替换旧版本，应用可能被结束，新版本启动时数据仍在。
- 设置页「应用更新」只显示当前版本和「检查更新」，不显示清单地址或签名配置；错误和「已是最新」写在检查更新这一行下面。

## 权限

`mygo.json` 已声明：

```json
"android": {
  "permissions": ["REQUEST_INSTALL_PACKAGES"]
}
```

第一次安装更新时，Android 会要求允许安心果「安装未知应用」。没有权限时弹窗会显示「去设置」，授权后回来再点「安装更新」即可。

FileProvider 由 MyGo 宿主声明（`<applicationId>.mygo.files`，覆盖 `cache/`），下载的 APK 放在 `cache/updates/`，不需要再加 provider。

## 本地测试

可以用本机 HTTP 服务模拟发布端：

```sh
mkdir -p /tmp/update-host
cp build/android/an-xin-guo-0.2.2.apk /tmp/update-host/
# 写 update.json，url 用 http://10.0.2.2:8000/...
python3 -m http.server 8000 --bind 0.0.0.0 --directory /tmp/update-host
```

模拟器访问宿主机用 `10.0.2.2`。开发时可以不改构建参数，把清单地址写进应用的 `updater.json`（正式包不应该依赖这个文件）：

```json
{"manifest_url":"http://10.0.2.2:8000/update.json"}
```

并允许安装：

```sh
adb shell appops set com.anxinguo.app REQUEST_INSTALL_PACKAGES allow
```

启动应用，等自动检查或到设置页点「检查更新」。下载完成后系统安装器会出现，确认即可。正式构建用上面的 `GOFLAGS` 把 HTTPS 地址写进 APK。

**注意**：ATD/SwiftShader 模拟器在播放页和启动阶段容易 ANR，截图也会黑屏；更新请求和 `last_check` 可以先在 logcat / `updater.json` / 服务器日志里确认，完整安装流程建议在真机上验证。

## 安全

- **同一签名**：所有更新必须用同一个 keystore；Android 会拒绝不同签名的覆盖安装。
- **versionCode 递增**：应用拒绝 `versionCode <= 当前` 的清单。
- **HTTPS + SHA-256**：防篡改和下载损坏；SHA-256 不是签名，真正的信任锚是 APK 的 Android 签名。
- **用户确认**：不做静默安装，不绕过系统安装器。
- **Play 商店**：如果上 Google Play，不要用 `REQUEST_INSTALL_PACKAGES` 自更新；用 Play In-App Updates 或让商店更新。

## 相关代码

| 文件 | 内容 |
| --- | --- |
| `update.go` | 清单、版本比较、下载、SHA-256、更新弹窗、自动检查 |
| `internal/appupdate/` | Kotlin native module：versionCode、权限、系统安装器 |
| `view_settings.go` | 设置页「应用更新」 |
| `mygo.json` | `REQUEST_INSTALL_PACKAGES` 权限 |
| `update_test.go` | 版本号、清单、下载校验的单元测试 |
