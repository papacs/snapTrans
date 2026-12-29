<div align="center">

# snapTrans

**Windows 选词翻译 · 截图翻译 · 截图标注**

[下载稳定版](https://github.com/papacs/snapTrans/releases/latest)　·　[中文官网](https://snaptrans.heyluckyme.com/)　·　[English](https://snaptrans.heyluckyme.com/en/)　·　[使用帮助](https://snaptrans.heyluckyme.com/support)　·　[更新记录](docs/RELEASE-NOTES.md)

<a href="https://snaptrans.heyluckyme.com/">
  <img src="website/assets/cover-zh.png" width="100%" alt="snapTrans 截图翻译示意，英文文章的选区内显示中文译文。点击进入官网体验原文对照" />
</a>

[快速开始](#start)　·　[界面预览](#screenshots)　·　[功能指南](#features)　·　[配置](#config)　·　[开发与测试](#develop)　·　[隐私](#privacy)　·　[赞赏](#donate)

</div>

在浏览器、PDF 或桌面软件里，按 <kbd>Alt</kbd> + <kbd>Q</kbd> 框住外语文字。**松开鼠标就开始翻译**，译文会在原选区内逐行出现。已经选好了文字？按同一组快捷键，能读取选区时会直接翻译，跳过截图和 OCR。

| 想做什么 | 默认快捷键 | 操作 |
| :--- | :--- | :--- |
| 读懂一段文字 | <kbd>Alt</kbd> + <kbd>Q</kbd> | 选词或框选，原位阅读译文 |
| 截图说明问题 | <kbd>Alt</kbd> + <kbd>W</kbd> | 标注、打码或滚动拼接，复制或保存 PNG |
| 起草回复 **· 预览版** | <kbd>Alt</kbd> + <kbd>R</kbd> | 框选消息，检查草稿后自行复制发送 |

<a id="start"></a>

## 快速开始

| 版本 | 适合谁 | 获取方式 |
| :--- | :--- | :--- |
| **v0.2.1** 稳定版 | 直接使用选词翻译、截图翻译和标注 | [Windows 10 / 11 x64 便携包](https://github.com/papacs/snapTrans/releases/tag/v0.2.1) |
| **v0.3.0-preview.22** 源码预览版 | 体验原文对照、截图回复、泰语、直接看图、Codex 和原选区重译 | [从 main 构建](#develop) · [本次更新](docs/RELEASE-NOTES.md) |

1. **完整解压**下载的 ZIP，保留随包附带的 RapidOCR 和默认中英文模型，运行 `snapTrans.exe`。
2. **右键托盘图标 → 设置**（Settings），填写模型服务的 API Key、接口地址和模型名称。确认 RapidOCR 状态，测试连接并保存。
3. **按 Alt + Q**，在屏幕上拖出选区，松手查看译文。快捷键冲突、识别失败或选区偏移时，可查看[排查指南](https://snaptrans.heyluckyme.com/support)。

> [!NOTE]
> 截图标注和本地识别无需 API Key。在线翻译由你选择的模型服务提供，可能产生费用。默认把识别出的文字发给模型。预览版开启“直接看图”后会发送框选图片。[了解数据处理](#privacy)

<details>
<summary><b>便携包目录、升级与回退</b></summary>

以下为预览版便携包布局。稳定版的随附文件以对应版本为准。

```text
snapTrans-vX.Y.Z-windows-x64/
├── snapTrans.exe
├── START-HERE.txt
├── Check-install.cmd
├── LICENSE
├── RELEASE-NOTES.md
├── THIRD-PARTY-NOTICES.md
└── RapidOCR-json_v0.2.0/
    ├── RapidOCR-json.exe
    └── models/
```

在 v0.3.0-preview.6 及以后的便携包中，可先双击 `Check-install.cmd` 离线校验随包 OCR 程序和默认中英文模型。检查不读取用户配置，也不启动托盘。升级时请完整解压到新文件夹，从托盘退出旧版后再运行新版。使用同一 Windows 账户时会沿用已保存的设置和历史。保留旧文件夹即可切回旧版。

回退前可在退出程序后备份 `%APPDATA%\snapTrans`，妥善保管其中的设置和历史。v0.2.1 会记录翻译历史，若不希望留存内容，请避免用它翻译。旧版保存设置会丢弃它不认识的选项。重新升级时，如果配置备份仍在，新版会沿用此前关闭历史记录的选择。请再次核对模型接入方式、目标语言和 OCR 空闲时间。

如果已开启开机自启，保存设置时会将启动路径更新为当前版本。回退时也请核对自启设置。

</details>

<details>
<summary><b>RapidOCR 路径和选词兼容性</b></summary>

原生选词翻译不依赖 OCR，也不向模型发送图片。默认截图翻译需要 RapidOCR；开启直接看图可绕过识别，文字提取、表格等本地功能仍需要 OCR。已验证自建 Windows EDIT 控件及 Chrome 测试页面的选区读取，其他应用取决于 UI Automation 支持情况。

RapidOCR 路径既可以填写文件夹，也可以填写完整可执行文件路径：

```text
./RapidOCR-json_v0.2.0
D:/Tools/RapidOCR-json_v0.2.0
D:/Tools/RapidOCR-json_v0.2.0/RapidOCR-json.exe
```

</details>

### 预览版里的三个细节

- **按住看原文** · 按住工具栏的「原文」或 <kbd>Space</kbd> 对照，松开恢复译文。翻译完成后按 <kbd>Ctrl</kbd> + <kbd>Enter</kbd> 复制并收起。[在官网试一试](https://snaptrans.heyluckyme.com/)
- **核对小字和金额** · 改进浅色小字和 ￥、€ 的识别。长表格流式更新时复用未变化的行。金额、日期和编号仍请对照原图确认。
- **托盘只留设置和退出** · 翻译、截图和回复继续用快捷键。有贴钉时，前往「设置 → 效率工具」恢复交互，或确认关闭全部贴钉。

<a id="screenshots"></a>

## 界面预览

<a href="docs/images/translation.png">
  <img src="docs/images/translation.png" width="960" alt="snapTrans 原位翻译：选区内显示中文译文，下方提供扩展、复制和切换翻译方向工具" />
</a>

<sub>应用界面截图使用演示内容，工具栏会随版本变化。点击图片查看大图。</sub>

<table>
  <tr>
    <th width="50%">浅色 · 截图与 OCR</th>
    <th width="50%">深色 · 趣味实验</th>
  </tr>
  <tr>
    <td><a href="docs/images/settings-light.png"><img src="docs/images/settings-light.png" width="460" alt="浅色设置页：六分类导航、截图快捷键、RapidOCR 路径和 OCR 预热开关" /></a></td>
    <td><a href="docs/images/settings-dark.png"><img src="docs/images/settings-dark.png" width="460" alt="深色设置页：梗解释、学习卡片、分享卡片和截图找不同的独立开关" /></a></td>
  </tr>
</table>

<details>
<summary><b>截图标注：用矩形和箭头突出重点</b></summary>

框选后直接标注，工具栏跟随选区，支持复制与保存图片。

[![截图编辑器：实际绘制矩形与箭头标注，选区下方显示完整工具栏](docs/images/annotation.png)](docs/images/annotation.png)

</details>

<details>
<summary><b>表格提取：识别后先检查，再复制 TSV 或 Markdown</b></summary>

仅在截图涂鸦中出现。截图框内的规则表格由本地 OCR 提供文字与位置，单元格可以直接修正。

[![表格提取：截图右侧为规则表格选区，左侧为可编辑的四行三列表格预览及 TSV、Markdown 复制按钮](docs/images/table-extraction.png)](docs/images/table-extraction.png)

</details>
<details>
<summary><b>分享卡片：给截图加上标题、留白和背景</b></summary>

在本机生成 PNG，保留已有标注；可以复制或保存，不会自动分享。

<p align="center">
  <a href="docs/images/share-card.png"><img src="docs/images/share-card.png" width="650" alt="分享卡片实际生成界面：带标题、渐变背景和留白的标注截图，以及复制和保存按钮" /></a>
</p>

</details>

<sub>截图来源与更新方式见 [图片说明](docs/images/README.md)。</sub>

<a id="features"></a>

## 功能指南

以下说明以源码预览版为准。使用稳定版时，请参考[对应版本说明](https://github.com/papacs/snapTrans/releases/tag/v0.2.1)。

<details>
<summary><b>选词与截图翻译</b></summary>

- **同一个快捷键**：选中文字按 Alt+Q 直接翻译，跳过框选和 OCR；不用 Ctrl+C，不读取或改写剪贴板。
- **兼容兜底**：应用不提供可靠选区、跨屏或超出可见范围时回到框选。文字读取限制 350ms，慢应用不会阻塞后续操作。

- **本地 OCR**：通过 RapidOCR 在本机完成文字识别。
- **可选直接看图**。在 AI 服务页开启“直接看图 · 精译跳过 OCR”，将框选截图直接发给视觉模型。安装本地快译包后，中英短句可以先看快译。
- **原位覆盖**：译文直接显示在截图选区上，不需要切换窗口。
- **快捷对照与复制**：译文出现后用鼠标按住工具栏的“原文”按钮，或按住 `Space` 查看原文，松开恢复译文。翻译完成后按 `Ctrl+Enter` 复制并收起。输入框和中文输入法合成期间不会触发这些结果快捷操作。
- **流式响应**：兼容 DeepSeek、LiteLLM 及其他 OpenAI-compatible API，也可接入本地 Codex / ChatGPT 订阅。
- **智能排版**：根据 OCR 文本块位置，在表格、表单和长文本之间自动选择合适布局。
- **翻译语言**：自动模式下，中文为主的内容译成英文，泰文、泰英混排及其他语言译成简体中文。也可固定译成简体中文、英文或泰语。
- **高 DPI 支持**：拖动时显示原图像素尺寸。松手后，翻译、复制、编辑和重试都沿用同一选区。每次冻结一块显示器，可在位于主屏左侧或上方的副屏操作。

</details>

<details>
<summary><b>截图回复助手</b></summary>

- 按 **Alt+R** 框选领导消息、聊天内容或帖子，松手即识别并生成一版回复。
- 提供 **自然得体 / 职场沟通 / 社交评论** 场景，可补充“我想表达”、修正原文或直接编辑结果。
- 支持停止、重新生成、复制；`Ctrl+Enter` 复制并收起，`Esc` 关闭。生成后由用户确认使用。
- 已有翻译结果可点击“帮我回复”，复用原文或截图。默认本地 OCR 后发送文字；回复面板可切换直接看图，上传框选区域，适合需要图片和聊天布局上下文的内容。
- Codex 接入使用原生流式传输、进程预热与复用，默认轻量思考，减少连接重试和额外等待。

交互、性能和质量设计见 [截图回复设计](docs/smart-reply-design.md)。

</details>

<details>
<summary><b>截图标注与滚动长截图</b></summary>

- 矩形、椭圆、实心箭头、自由画笔
- 马赛克、文字、表情标注
- 自定义标注颜色与撤销
- 微信式手动滚动长截图：在选区内使用原窗口滚轮或滚动条，旁边同步预览完整长图；点击完成或按 Enter 生成长图，按 Esc 取消
- 编辑截图时可按 Enter / Ctrl+C 完成并复制，Ctrl+S 保存，Esc 取消；输入文字、中文输入法合成和子工具面板优先处理各自的按键
- 从截图工具栏提取规则表格：本地 OCR 推断行列，预览中可编辑单元格，再复制为 TSV 或 Markdown
- 文字或表格重新识别失败、返回空结果时，保留已手动修正的内容，仍可继续编辑、复制或重试
- 完成后复制到剪贴板，或通过 Windows 原生对话框保存 PNG
- 工具栏自动贴合选区并避让屏幕边缘

</details>

<details>
<summary><b>桌面体验</b></summary>

- 全局快捷键可视化录入
- Windows 托盘右键菜单只保留“设置”和“退出”，英文界面显示 `Settings` 和 `Quit`。使用快捷键进行翻译、截图与回复。
- RapidOCR 在框选时预热，空闲后释放内存。识别进程异常断开时会在原超时时限内重试一次。
- 启动时并行校验随包引擎与模型。中大选区根据画面内容选择无损压缩，减少文字截图在本机的传输量。
- 默认中英文 OCR 可还原部分 Windows ClearType 极小字，增强渐变和明暗波纹背景上的低对比度文字，并跳过大选区的纯色留白。可减轻部分照片明暗交界处的小字漏读，以及 Excel 重复绿色角标对金额的干扰。识别不清时最多额外在本机识别一次。金额、日期、编号等重要内容请对照原图确认。
- 流式译文逐行覆盖，保留未译行、独立金额、日期和编号。在可识别的表格边框内，译文尽量沿用原列的对齐方式和字号。长段落先在原列换行，空间不足时可向下、向右利用空白，仍有省略时可打开“完整译文”。
- 能逐行对应原文时，应用会核对译文中的金额、日期、时间和长编号。数字不一致时，画面保留原图，完整译文和复制文本保留该行 OCR 原文，并在工具栏提示。不同的数字格式也可能触发保留。直接看图没有可比对的 OCR 行。
- 自带引擎的单次与常驻识别均通过管道传图，避免中文、特殊字符临时路径导致识别失败
- 自带 RapidOCR 使用经过校验的缓存模型副本启用 CPU 推理优化，保留分辨率与文字方向检测；自定义引擎、模型或缓存不可用时沿用原调用方式，不修改原文件
- 最近 50 条翻译历史
- 自动复制、开机自启、连接测试和本地诊断日志
- 频繁截图时内存紧张，可在“设置 → 截图与 OCR”开启“低内存模式”。保存后从托盘退出并重新打开。该选项只改变界面渲染方式，OCR 和翻译方式不变。若拖动选区变慢，可关闭并重启恢复默认。
- 中英文设置界面与单实例保护

</details>

<details>
<summary><b>可靠性与输入模式</b></summary>

- Codex 在框选期间准备连接和临时会话。松开鼠标就开始翻译。日志区分连接、输入就绪、模型首次活动和首段译文，方便定位网络或服务响应慢的环节。
- 开启“直接看图”后，连接测试发送内置色块并核验模型回答，不使用真实截图。看图翻译失败或中断时，可点击“改用 OCR 重试”，仅覆盖当前选区的输入模式。
- 设置 → 历史与收藏中的“记录翻译历史”控制后续翻译是否落盘，旧配置默认开启；关闭不会删除已有历史。回复内容仍不自动保存。
- 配置和历史使用同目录临时文件替换及上一份有效备份；损坏历史没有可用备份时先隔离，再恢复新增。清空与删除同步处理备份。重新打开时会核对旧版删除的历史条目。历史主文件缺失时显示空列表，不自动恢复旧记录。
- API 流必须明确正常完成才缓存译文；半截输出显示为未完成。首字前意外断流最多重试一次，已经输出的内容不自动重复请求。
- 退出、关闭选区或修改翻译配置会取消相关旧任务；完成后的迟到事件不再改写译文和布局。
- 保存设置时新开的选区不会被旧保存回调隐藏；取消长截图后，旧完成结果不会再复制到剪贴板。
- 三个快捷键支持互换与轮换；注册或保存失败时恢复原绑定。设置页版本号可悬停查看完整构建标识，发布脚本拒绝打包与源码不符的旧程序。

在 Windows 上运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/desktop-smoke.ps1 -Automated` 可执行桌面端测试并查看实机检查清单。加上 `-NativeWindows` 可用独立的 Wails 窗口逐屏检查全屏范围、设置窗口位置和贴图缩放。测试时会短暂显示红色贴图，不会截取桌面或调用模型。浏览器还可复测五档缩放下的导出像素及中英文设置页布局，详见[测试步骤](CONTRIBUTING.md#browser-dpi-and-pixel-check)。

</details>

<details>
<summary><b>可开关的扩展工具</b></summary>

设置顶部提供六张固定分类卡片：AI 服务、截图与 OCR、翻译设置、效率工具、趣味实验、历史与收藏。点击卡片只显示对应内容；导航和底部保存 / 取消始终可见，切换分类保留未保存编辑，本次运行内记住上次分类。支持方向键、Home / End 切换；保存时自动定位填写错误的字段。学习卡片在“历史与收藏”中管理。

在设置里的“效率工具 / 趣味实验”逐项开启或关闭。翻译仍然松手即开始，不增加确认步骤。截图与翻译结果工具栏的 **扩展工具** 按钮打开统一面板。

| 功能 | 默认 | 使用方式 |
| --- | --- | --- |
| 提取文字 | 开启 | 截图工具栏提取原文，可编辑、合并换行或恢复 OCR 换行；仅本地运行 |
| 表格提取 | 开启 | 仅在截图涂鸦工具栏使用；本地 OCR 推断规则表格的行列，预览编辑后复制 TSV 或 Markdown |
| 截图 / 译文贴钉 | 开启 | 扩展工具中贴钉；拖动移动，滚轮缩放，Ctrl+滚轮调透明度；右键开启鼠标穿透或关闭 |
| 解释 / 三句话摘要 | 开启 | 在扩展工具里编辑选区文字，再主动点击操作；复用当前模型配置 |
| 隐私遮挡助手 | 开启 | 截图扩展工具中本地检测邮箱和常见电话，检查候选项后用实心色块遮挡；一次撤销整批遮挡 |
| 历史搜索 / 收藏 | 开启 | 在设置中搜索原文与译文、收藏和导出 Markdown；收藏不受最近 50 条限制 |
| 文字梗解释 | 关闭 | 开启后解释俚语、双关、语气；仅支持文字上下文，不分析画面 |
| 学习卡片 | 关闭 | 编辑原句、释义和例句后本地保存；可选择调用模型生成笔记，在设置里搜索、删除、导出 Markdown |
| 分享卡片 | 关闭 | 给当前截图增加标题、留白和背景，或从翻译结果生成双语 PNG；复制或保存，不自动分享 |
| 截图找不同 | 关闭 | 手动记住基准图，再截相同尺寸区域进行像素对比；红色标出变化 |

注意：

- 解释、摘要、梗解释和生成学习笔记只在主动点击后发送文字，截图不上传。生成内容可能有误，需要核对。
- 关闭扩展面板、开始新截图或打开设置会取消对应的文字流，旧请求不会覆盖新结果。
- 贴钉是独立 Windows 原生窗口，最多 12 个，不影响继续截图。有贴钉时，打开 **设置 → 效率工具**，点击“恢复交互”可取消鼠标穿透并恢复不透明度。点击“关闭全部”并确认可关闭所有贴钉。退出程序时关闭全部贴钉，不落盘保存截图。
- 隐私检测可能漏检，只覆盖邮箱和常见电话；命中时遮挡整个 OCR 文本块。分享前务必检查，不能将“没有匹配项”当作没有隐私内容。
- “清空最近”保留收藏与学习卡片；关闭功能开关不会删除保存的数据。收藏和卡片沿用本地历史文件，包含明文原文及笔记。
- 截图对比不自动对齐，不解释语义变化。基准图只保留在内存，退出程序或关闭对比功能后清除。
- 表格提取按 OCR 文字块位置推断规则矩形表格，不识别跨行、跨列的合并单元格；OCR 或行列判断不准时可在预览中手动修正。
- 图片处理限制为 1600 万像素；分享卡片文字最多 12000 字符。浏览器预览演示模型回复，不执行真实 OCR 或 API 请求，原生贴钉仅在 Windows 应用可用。

扩展设计、边界与后续计划见 [docs/EXTENSIONS.md](docs/EXTENSIONS.md)。

</details>

<a id="config"></a>

## 配置说明

<details>
<summary><b>API 参数与通用设置</b></summary>

默认配置与当前代码保持一致：

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| 翻译快捷键 | `Alt+Q` | 优先选中文字直译，无可靠选区则框选翻译 |
| 截图涂鸦快捷键 | `Alt+W` | 松开鼠标后进入标注模式 |
| 模型接入方式 | API 密钥 · OpenAI 兼容接口 | 可切换到本地 Codex · ChatGPT 订阅 |
| API Base URL | `https://api.deepseek.com` | 支持 OpenAI-compatible 服务 |
| 模型 | `deepseek-v4-flash` | 可替换为服务商暴露的模型 ID |
| 直接看图 · 精译跳过 OCR | 关闭 | 开启后上传选区截图，需要支持图片的模型 |
| 翻译优先速度 | 开启 | Codex 翻译使用精简指令，Luna 使用轻量思考；回复按原设置 |
| RapidOCR 路径 | `./RapidOCR-json_v0.2.0` | 支持文件夹或 EXE 路径 |
| OCR 超时 | `15s` | 单次识别最大等待时间 |
| 翻译超时 | `60s` | 翻译接口无响应时的最大等待时间 |
| 翻译目标语言 | 自动识别 | 也可固定为简体中文、英文或泰语 |
| 本地 OCR 识别语言 | 默认（中文 + 英文） | 可选泰语 + 英文或中英泰自动，首次保存需联网下载泰语包 |
| 保持 OCR 预热 | 开启 | 连续截图时复用本地识别进程，关闭后按需启动 |
| 空闲多久后释放 OCR 内存 | 5 分钟 | 可选 1、5、15 分钟或始终保留。释放后，下次框选翻译时会自动唤醒，首次识别可能稍慢 |

设置会保存到当前用户的系统配置目录。开发环境也可以通过根目录 `.env` 提供配置：

```dotenv
LLM_API_KEY=your_api_key
LLM_BASE_URL=https://your-openai-compatible-host/v1
LLM_MODEL=your-model-id

RAPIDOCR_EXE_PATH=./RapidOCR-json_v0.2.0
RAPIDOCR_TIMEOUT_SECONDS=15
SNAPTRANS_TRANSLATION_TIMEOUT_SECONDS=60

SNAPTRANS_SHORTCUT=Alt+Q
SNAPTRANS_SCREENSHOT_SHORTCUT=Alt+W
SNAPTRANS_AUTO_DIRECTION=true
SNAPTRANS_PERSISTENT_OCR=true
SNAPTRANS_AUTO_COPY=false
```

> 请勿提交真实 API Key、`.env`、OCR 二进制文件或本地配置。

</details>

<details>
<summary><b>纠正译文</b></summary>

在结果工具栏点“重新翻译”，可以直接切换中、英、泰目标语言，或者为当前选区改用中英 OCR、泰英 OCR、中英泰自动 OCR 或直接看图。选词翻译只提供文字操作。首次使用泰英 OCR 需要先在设置中准备语言包。

选择“重新生成译文”会请求模型重新翻译，跳过已有译文缓存。请求失败或中断时可恢复上一份完整译文。以上操作不修改全局设置，切换到直接看图会发送选区图片。查看菜单不会发起请求。

来回对照多个选区时，本地 OCR 可在 2 分钟内复用最近 4 份识别结果。关闭“记录翻译历史”时仅保留最近 1 份。重新截图后会核对选区像素、尺寸和识别设置。缓存只在内存中保存识别文字、位置和匹配信息，不保存截图。全部结果共用 64 KiB 识别文本和 2048 个文字框的上限，超出上限的单次结果仍完整返回。到期自动释放。切换历史记录开关、清空最近记录或删除收藏也会清除本地 OCR 缓存。

中英文常见界面短语可直接在本机翻译，例如“Save changes”和“检查更新”。只有选区的所有非空行均命中内置词表才使用本地直译。若有自定义提示词、术语表、指定泰语目标或选择重新生成，则跳过本地词表。

直接看图或原位排版显示不下译文时，点“完整译文”可以选取文字、复制全文或将整篇译文复制为白底图片。按 Esc 先关闭全文，再按一次退出选区。

</details>

<details>
<summary><b>Windows 泰语翻译</b></summary>

进入 **设置 → 翻译设置**。目标语言决定译文用什么语言，本地 OCR 识别语言决定从截图读取什么文字。

| 场景 | 翻译目标语言 | 本地 OCR 识别语言 |
| --- | --- | --- |
| 中文、英文、泰文分行混排 → 简体中文 | 简体中文 | 自动 · 中文、英文、泰语 |
| 泰语或泰英混排 → 简体中文 | 自动识别或简体中文 | 泰语 + 英文 |
| 泰语 → 英文 | English | 泰语 + 英文 |
| 中文或英文 → 泰语 | ไทย · 泰语 | 默认（中文 + 英文） |

- **直接看图**。在 AI 服务中开启“直接看图 · 精译跳过 OCR”，只需选择目标语言。模型接收选区截图，识别质量取决于视觉模型。选词翻译直接使用选中的文字。这两种输入都无需安装泰语 OCR。
- **本地 OCR**：关闭直接看图，使用随包 RapidOCR-json v0.2.0。首次选择“泰语 + 英文”或“自动”并保存时，从 ModelScope 下载约 7.6 MiB 的 [RapidOCR PP-OCRv5 泰语识别模型和字典](https://github.com/RapidAI/RapidOCR/blob/v3.10.0/python/rapidocr/default_models.yaml)。文件通过 SHA-256 校验后缓存于 `%LOCALAPPDATA%\snapTrans\ocr-models`。准备失败时保留原设置。此选项也影响文字提取和表格等本地 OCR 功能。
- **自动识别**会并行运行中英和泰英两个本地识别模型，根据文字块位置和置信度逐行取舍，只把合并后的文字用于翻译。同一行同时包含中文和泰文时仍可能漏字。只处理一种语言组合时，选对应的单模型更节省 CPU 和内存。
- **术语表和自定义指令**：两种模式都适用。例如，泰译中可添加 `ยอดรวม -> 应付总额`。测试中视觉模型曾将泰文发票标题误读为“通知单”，本地 OCR 正确识别了标题。处理票据时请核对原文、金额和日期。

</details>

<details>
<summary><b>本地 Codex / ChatGPT 订阅</b></summary>

1. 安装本地 Codex 桌面版，或安装 [Codex CLI](https://learn.chatgpt.com/docs/cli)：`npm install -g @openai/codex`。
2. 在设置 → **AI 服务** → **模型接入方式** 选择 **本地 Codex · ChatGPT 订阅**。
3. 点击 **检测登录与模型** 复用本机已有的 ChatGPT 登录；未登录时，点击 **登录 ChatGPT 订阅**，在浏览器中完成授权，也可以先运行 `codex login`。
4. 从模型输入框的候选列表选择可用模型，或填写完整模型 ID；留空使用 Codex 返回的账号默认模型。
5. 点击 **测试连接** 验证实际模型调用，然后保存。截图翻译、选词翻译与文字扩展功能均使用所选接入方式。

“响应速度与思考强度”默认为轻量思考，适合翻译和短回复。可按需提高强度；“跟随本机 Codex 设置”会继承本机配置，较高强度可能增加首字等待。应用会预热并复用本地进程，每次请求使用独立临时会话，空闲 5 分钟后释放。

文字翻译与直接看图都会提前准备独立临时会话。直接看图在进入框选时按当前目标语言或自动识别模式准备，预热期间不发送截图或用户回合。实际请求只使用模型、完整指令和思考强度都匹配的会话，每个会话只用一次。完成后后台准备下一个。参见 [Codex 官方预连接](https://github.com/openai/codex/pull/10698) 与[启动阶段说明](https://github.com/openai/codex/pull/22198)。

松开鼠标时，如果后台进程还在启动，最多等 150 毫秒。账号检查和建会话各有最多 1 秒的交接时间，短超时会进一步缩短等待。账号检查较慢时会临时启动一个备用进程，先就绪的一方接手，只有一个进程提交内容。同一进程内成功的登录检查复用 60 秒。

Windows 自动检测到桌面版 Codex 且指定了模型时，翻译进程可通过 [model_catalog_json](https://developers.openai.com/codex/config-reference) 使用 Codex 已有的模型列表，减少翻译中途联网刷新。启动时要求缓存不到 5 分钟、CLI 版本匹配且包含所选模型。自定义路径、配置档案、已有自定义模型列表、缓存失效或加载失败时使用原来的模型发现流程。不会修改 Codex 配置或缓存，登录与模型检测仍走原流程。

翻译进程单独禁用编码钩子与插件，不修改本机 Codex 配置。订阅请求使用 Codex 自身的 OpenAI 接入与传输回退。轻量或无思考请求在模型接受请求后，持续 20 秒没有任何模型活动时，会在总超时内重新连接一次；会话准备不计入这个空闲时间，思考进度会重置计时，输入回显不会延长等待。空闲进程意外退出时也可在首字前恢复一次；已输出文字、主动取消和总超时不会触发重发。

订阅模式的“翻译优先速度”默认开启：仅翻译使用精简指令，GPT-6 Luna / GPT-5.6 Luna 使用本地模型列表支持的轻量思考（low）；回复和其他文字操作继续使用原强度。所选强度会同时用于创建会话和生成回复。关闭该开关可恢复原翻译指令和思考设置。术语表、自定义翻译指令、行号与漏行补译继续生效。

成功译文会在本次运行的内存中短暂复用：最多 16 项、每项 64 KiB、10 分钟有效。相同输入、接入、模型、方向与翻译设置才能命中，失败和未完成结果不复用，回复不使用此缓存。相同选区也可在有效期内复用本地 OCR 结果，像素、尺寸或 OCR 配置变化会重新识别。此机制不写额外缓存文件，不能保证新内容的首次模型请求秒出。

“直接看图 · 精译跳过 OCR”默认关闭，适用于订阅接入和支持图片的 OpenAI 兼容接口。截图翻译与截图回复上传选区 JPEG（长边最多 1600 像素，不放大小图）。在 Codex 优先速度模式下，普通翻译会裁去小选区四周完全同色的多余留白，保留至少 4 像素边距，方便重复框选复用结果。默认以整段显示译文，历史仅保存精译和截图标记。面板保持可读字号并随内容扩展，超出屏幕可滚动。能原位排版时，复制译后图片会保留选区的原始背景和未覆盖内容。完整译文视图中复制图片会生成纯文字卡片。回复面板支持单次切回 OCR。选中文字始终走纯文字通道。模型不支持图片时会显示错误，可关闭开关后重试。

**可选中英本地快译**。在 Windows x64 上从源码目录运行 `python -I scripts/install-local-preview.py` 后重启 snapTrans。已用 Python 3.10 验证。安装脚本下载并校验模型，将依赖单独放在 `%LOCALAPPDATA%\snapTrans\local-translation\v1`，总共约 276 MiB。需要保留对应的 Python 解释器。模型来源见 [第三方说明](THIRD-PARTY-NOTICES.md)。

- 选择 Codex 并开启“翻译优先速度”。按快捷键后照常框选。直接看图时，本地 OCR 用于快译和排版，选区图片同时交给 Codex 精译。纯文字模式复用已有文字。每次翻译只走原有的云端请求流程。
- 直接看图时，横向链接和段落按原位置、底色和字号排版。开启常驻 OCR 后，较大的选区会先识别上方内容，再补齐下方内容。没有明显行间空白时，两段各多读一小截，按文字框中心归属分段。快译分批显示，未完成的段落保留原文。按住空格可看原图。
- “本地快译 · 精译中”表示当前内容是初稿，可能有误。精译在原文字框内更新，保持位置、字号、行高和背景。放不下或无法对齐时保留该处快译或原文，工具栏会显示提示，点击“完整译文”可查看全部正式结果。没有可用坐标时使用译文卡片。历史和自动复制仅使用正式结果。精译失败时会保留并标明初稿。
- 直接看图的本地排版限 150 万像素、96 个文字块。文档按段快译，每段最多 240 个字符。短句和选词快译限 10 行、600 字符。自定义指令、术语表、强制刷新和其他目标语言跳过快译。快译进程闲置 5 分钟退出，下次使用时重新加载。
- 关闭“翻译优先速度”即可停用。若只想卸载快译包，退出程序后移除上述 `v1` 目录即可。默认安装包不包含 Python 或模型。

留空路径时，Windows 优先检测桌面版 Codex 的最新本地运行程序，再从 PATH 检测 CLI；也支持自动解析 npm 安装的 `codex.cmd`。检测失败时可填写 `codex.exe` 的完整路径。需要支持 App Server 且能够解析本机 Codex 配置的版本；如果 CLI 报配置不兼容，请升级 CLI 或指定桌面版 Codex 的运行程序。

此模式通过本地 Codex App Server 调用订阅；凭据保存和续期由 Codex 管理，snapTrans 不读取或复制 `auth.json`。授权会与本机 Codex CLI 共享；Codex 中仅配置 API Key 不视为订阅登录。是否可用取决于账号实际权限、模型与剩余额度。切换接入方式会保留原有 API 参数。

订阅模式将识别后的文字或主动开启的选区截图发送给 Codex 所使用的在线模型。每次请求使用临时会话；测试连接也会调用模型并消耗额度。浏览器预览不能检测、授权或测试本机模型，会明确提示使用桌面版。

接入设计参考 [pi-ai 的 Provider / Auth / Model 分离](https://github.com/earendil-works/pi/blob/main/packages/ai/README.md)，协议使用 [Codex App Server 官方文档](https://learn.chatgpt.com/docs/app-server)。

</details>

<a id="develop"></a>

## 本地开发

[Go](https://go.dev/) · [Wails v2](https://wails.io/) · [Vue 3](https://vuejs.org/) · TypeScript · RapidOCR

### 环境要求

- Windows 10/11
- Go 1.22+
- Node.js 22+ 与 npm
- Wails v2 CLI
- RapidOCR-json v0.2.0（Windows x64 构建时自动准备）
- 真实翻译需要兼容 API 凭据或预览版支持的本地 Codex 授权

### 安装与启动

```powershell
git clone https://github.com/papacs/snapTrans.git
cd snapTrans

Copy-Item .env.sample .env

cd frontend
npm install
cd ..

wails dev
```

如需单独预览前端，在项目根目录执行以下命令。

```powershell
cd frontend
npm run dev
```

浏览器预览模式会生成模拟截图和流式翻译事件，不依赖 Wails 或本地 OCR。

<details>
<summary><b>构建 Windows 便携包与复用 OCR 依赖</b></summary>

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build.ps1
```

此入口执行完整 `wails build` 并写入构建标识。Windows 偶发占用 Go 临时 `a.out.exe` 或
`wailsbindings.exe` 时，等待 1 秒、2 秒后最多重试两次；普通编译错误、权限错误以及
正在运行的最终程序被占用时直接失败，不关闭进程、不清理缓存，也不改变安全软件设置。
原生 `wails build` 仍可使用。指定输出名可添加 `-OutputName snapTrans-test.exe`；
只有已准备好前端产物时才使用 `-SkipFrontend`。

Windows x64 下，`wails build`（以及 `wails dev` 的初次编译）会通过构建钩子自动准备
RapidOCR-json v0.2.0 和模型，输出到 `build/bin/RapidOCR-json_v0.2.0/`。
首次需要联网访问 GitHub Releases 和 npm registry；下载固定版本并校验 SHA-256，
缓存保存在 `build/ocr-cache/`。已有完整 OCR 输出目录时直接复用，无需再次下载。
下载或解压失败会中止构建并提示原因。

已有项目根目录下的 `RapidOCR-json_v0.2.0/` 会自动复制到构建输出，原目录保留。
其他位置的完整 OCR 目录也可手动复用，无需移动原文件：

```powershell
.\scripts\ensure-rapidocr.ps1 -SourceDirectory 'D:\Tools\RapidOCR-json_v0.2.0'
.\scripts\build.ps1
```

分发时请保留 `snapTrans.exe` 同级的整个 OCR 文件夹，或运行
`.\scripts\package-release.ps1 -Version 0.3.0-preview.22 -ExecutableName snapTrans-preview.exe -OutputDirectory dist/preview` 生成包含依赖的 ZIP。
OCR 二进制、模型和下载缓存均不提交到源码仓库。

</details>

<details>
<summary><b>运行测试与类型检查</b></summary>

```powershell
# 前端测试、类型检查与生产构建
cd frontend
npm test
npm run typecheck
npm run build

# Go 后端测试
cd ..
go test ./...
```

重点测试范围包括：

- DPI 与截图选区坐标映射
- 截图/翻译状态切换和过期事件隔离
- OCR 输出解析、常驻 worker 与回退策略
- 配置迁移、三组快捷键和历史记录
- 翻译布局、流式输出与截图标注几何

</details>

<details>
<summary><b>项目架构与目录说明</b></summary>

```text
snapTrans/
├── main.go                        # 进程入口、单实例保护与资源嵌入
├── internal/
│   ├── desktop/                   # Wails 控制器、工作流与 Windows 原生界面
│   ├── capture/                   # 屏幕捕获、DPI 与显示器元数据
│   ├── config/                    # 用户配置、默认值与环境变量
│   ├── hotkeys/                   # 全局快捷键注册
│   ├── ocr/                       # RapidOCR worker、解析与回退
│   ├── translator/                # OpenAI-compatible 流式翻译
│   ├── history/                   # 本地翻译历史
│   ├── autostart/                 # Windows 开机自启
│   ├── logfile/                   # 本地诊断日志
│   └── singleinstance/            # 单实例保护
├── frontend/src/
│   ├── App.vue                    # 捕获、翻译和设置主状态机
│   ├── components/                # 截图标注等独立组件
│   ├── services/backend.ts        # Wails 调用边界与浏览器 fallback
│   ├── utils/selection.ts         # 坐标映射、裁剪与翻译布局
│   └── utils/annotations.ts       # 标注几何与 Canvas 渲染
├── scripts/                       # 发布包等可复现维护脚本
└── website/                       # Cloudflare Pages 双语官网
```

核心数据流：

```text
全局快捷键
   ↓
冻结当前显示器 → 框选区域 → 本地 RapidOCR 或直接看图
   ↓                           ↓
截图涂鸦 / 复制 / 保存        发送文字，或主动开启的选区截图
                               ↓
                     API / Codex 订阅流式翻译
                               ↓
                         原屏幕区域覆盖显示
```

</details>

<a id="privacy"></a>

## 隐私与安全

- 默认截图和 OCR 处理保留在本机，模型仅接收识别文字。开启“直接看图”后会上传框选区域，不上传整屏；回复面板可查看本次发送的截图。截图不写入回复历史或本地日志。
- API Key 保存在用户本地配置中，不应写入源码或提交到 Git。
- snapTrans 不包含遥测；错误和耗时只写入本地日志。
- GitHub Release 便携包包含 RapidOCR-json v0.2.0 及所需模型；Windows x64 源码构建会自动准备该依赖，首次构建需要联网。

稳定版 v0.2.1 会在本机记录翻译历史。处理敏感资料前，请确认模型服务的数据政策与本机留存设置。[隐私政策](https://snaptrans.heyluckyme.com/privacy)

## 参与贡献

[反馈问题](https://github.com/papacs/snapTrans/issues) · [贡献指南](CONTRIBUTING.md) · [开发约定](AGENTS.md) · [待办事项](docs/TODO.md)

1. 松开鼠标后立即翻译，不增加确认步骤。
2. DPI、多显示器和坐标映射保持正确。
3. 前后端调用统一通过明确边界，并为状态转换和解析行为补充测试。
4. 不提交 API Key、OCR 二进制、生成构建产物或本地配置。

<a id="donate"></a>

## ☕ 请开发者喝杯咖啡

snapTrans 免费开源。如果它帮到了你，欢迎通过微信或支付宝进行小额赞赏，支持后续维护。

**单次、自愿、无订阅，赞赏与否不影响任何功能。** 建议 ¥5 / ¥10 / ¥20（人民币），金额随意，请在支付应用内填写。在线翻译的模型服务费用仍由你自行承担。

<details>
<summary><b>展开微信与支付宝赞赏码</b></summary>

| 微信赞赏 | 支付宝赞赏 |
| :---: | :---: |
| <img src="website/assets/support-wechat.png" alt="微信收款二维码，收款人 666(*聪)" width="240" /> | <img src="website/assets/support-alipay.png" alt="支付宝收款二维码，收款人 PAPA(*聪)" width="240" /> |
| [查看微信原图](website/assets/support-wechat.png) | [查看支付宝原图](website/assets/support-alipay.png) |

打开对应应用扫码，或保存原图后从相册识别；付款前请核对收款人。感谢你的支持！

</details>

也可以前往[官网赞赏区](https://snaptrans.heyluckyme.com/#donate)，展开二维码、查看或保存原图。

---

<div align="center">

[MIT License](LICENSE)　·　[snapTrans 官网](https://snaptrans.heyluckyme.com/)　·　[返回顶部](#snaptrans)

</div>
