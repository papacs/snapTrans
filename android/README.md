# snapTrans Android

[下载 Android 预览版](https://snaptrans.heyluckyme.com/android) · [安装与更新说明](https://snaptrans.heyluckyme.com/support#android)

适用于 Android 8.0 及以上版本，当前支持英文翻译为简体中文。

## 上手

1. 联网打开应用，点「下载英中离线包」。首次准备约 35 MB，需能访问 Google 下载服务。显示「离线可用」后可断网使用，无需 API Key。
2. 点「开启屏幕翻译」，按系统提示允许悬浮窗和截屏。回到要阅读的应用，轻点双气泡按钮翻整屏。直接拖动可更换位置，松手自动吸附到最近的左右边缘并记住高度。长按约 0.36 秒后上下滑动选段，松手翻译。左手模式可一起切换悬浮按钮和阅读工具栏的方向。
3. 阅读时画面暂时冻结。按住「原文」对照，轻点锁定或切回。点段落或「逐段」可查看全文。橙点表示译文放不下、底色复杂或需要核对。长按「×」约 0.36 秒后上下拖动工具栏，逐段对照面板会跟着移动。松手后保持位置，轻点状态文字可快速切到顶部或底部。轻点「×」退出阅读。
4. 在通知或首页停止服务可释放截屏授权。再次开启需重新授权。也可通过快捷设置磁贴启动和切换。
5. 无需悬浮窗时可用系统分享菜单将 16 MB 以内的截图发送给 snapTrans。
6. 在首页底部点「检查更新」，有新版本时点下载，按系统提示覆盖安装。0.2.0 用户可直接从官网下载并覆盖。

## 本地与精译

- 拉丁文字识别随包提供。应用按需挂接截屏表面，截图仅在内存中使用。关闭阅读时取消任务并释放静帧，识别器用完后释放最后一份引用。
- 整屏一次识别，先翻正文。服务在内存中缓存上一帧的摘要和识别结果，只有画面完全一致时才复用。旋转会关闭阅读层。
- 云端精译默认关闭。开启时填写自己的兼容接口、模型和 API Key 并保存。只发送待译范围内筛选后的英文，截图不上传。正式版要求 HTTPS，调试版额外允许模拟器主机 `10.0.2.2`。
- 精译只在原框内更新，保留原有坐标、字号和颜色。过长时保留能放下的版本，通过逐段对照查看全文。数字校验失败时提示核对。
- 状态栏毫秒数从松手到首段译文绘制。整屏包含正文时短按钮不计入正文耗时。使用 `adb logcat -s snapTrans:I` 查看取帧、整屏识别和首段绘制耗时。冷启动、同页缓存和新页请分开统计。

## 构建与验证

```powershell
cd android
.\gradlew.bat testDebugUnitTest lintDebug assembleDebug assemblePreview assembleRelease
# 连接测试设备后执行绘制回归
.\gradlew.bat connectedDebugAndroidTest
```

调试包位于 `app/build/outputs/apk/debug/app-debug.apk`。正式构建的 `app/build/outputs/apk/release/app-release-unsigned.apk` 仍需签名。

[屏幕捕获与会话](https://developer.android.com/media/grow/media-projection) · [ML Kit 设备端翻译](https://developers.google.com/ml-kit/language/translation/android) · [设计与验收目标](../docs/android-reader-design.md)

## 发布 Android 预览版

1. 在 `app/build.gradle.kts` 递增 `versionCode` 和 `versionName`。保留最初 0.2.0 使用的测试证书及其私钥安全备份，不要将密钥或本地配置提交到仓库。预览渠道关闭调试，使用原测试证书保证覆盖安装，不用于商店正式发布。
2. 在原签名环境中构建 `assemblePreview`，在仓库根目录执行 `./scripts/prepare-android-preview.ps1`。脚本核对包名、签名、可调试标志和版本，复制 APK 至 dist，生成官网更新清单和固定下载入口。
3. 验证覆盖安装和功能，提交源码和清单。使用对应提交发布独立的 GitHub 预发布版 `android-v<版本号>`，附件名为 `snapTrans-Android-<版本号>.apk`。保留 Windows 稳定版的 Latest 标记。
4. 核对远端附件的 SHA-256 和清单一致，再部署 website 至 Cloudflare Pages 的 snaptrans-site 项目。验证 `/android` 的下载、`/android-version.json` 和应用检查更新。
