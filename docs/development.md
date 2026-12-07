# 维护导览

本项目为 Go/MyGo 原生 Windows 应用。启动入口位于 cmd/quesora，模块路径为 github.com/ispacewang/quesora-native。共享模型与判题在 internal/domain，文件导入在 internal/importer，原生界面和操作编排在 internal/desktop，嵌入资源由 internal/assets 持有，版本注入集中在 internal/buildinfo。第三方 XLS 兼容副本的版权和原始注释保留，变更记录在 third_party/xls/QUESORA_CHANGES.md。

## 当前包边界

- cmd/quesora 只调用 desktop.Run，负责可执行程序入口。
- domain 提供 Question、Response、判题与选项映射，不依赖 MyGo 或 SQLite。
- importer 依赖 domain，负责 Excel/CSV 读取、表头发现和标准化，返回 Result。
- assets 提供统一的内嵌资源，源码资源目录与安装器图标原稿分开。
- desktop 组合上述模块，持有 UI 状态与串行任务，负责 Beta 开关、取消、文件选择、安装器启动以及结果回写。
- ai 与 updater 的纯服务测试在各自包内，desktop 的集成测试覆盖开关、取消、安装交接等用户流程。
- 服务商目录与题型顺序通过返回副本的函数提供，调用者不能改写共享目录。

第二批新增 ai、updater、exportpdf 和 storage 服务包。ai 负责服务商目录、HTTP、密钥配置、响应解析与去重，updater 负责发布发现、下载和校验，exportpdf 接收捕获的 Paper 数据生成文件，storage 管理 SQLite 仓储、只读打开、数据快照和恢复事务。它们不依赖 desktop 或 MyGo。

SQLite 题库仓储已由 internal/storage 管理，desktop 仅保留考试/错题本与学习设置的业务解释。app_state.go 按外观、设置/恢复、练习、错题、考试、历史和题库分组；app 只组合这些窗口状态以及运行时服务。新增业务规则优先放入 domain，文件解析规则放入 importer，界面状态继续由 desktop 的 UI 线程拥有。

## 入口与职责

| 领域 | 主要文件 | 约束 |
| --- | --- | --- |
| 启动/原生视图 | cmd/quesora/main.go、internal/desktop/{main,view,quiz,native_dialogs}.go | 快照启动不打开用户数据库；模态窗口隔离练习快捷键 |
| 题库导入 | internal/importer/*.go | 先识别容器，再识别表头说明；未知或冲突行报告来源，不伪造答案 |
| 练习 | internal/domain/*.go、internal/desktop/practice_*.go | 最近提交与本次访问分开，答案始终使用原始选项索引 |
| 考试/PDF | exam.go、exam_setup*.go、exam_view.go、exam_pdf.go | 固定题序和映射，独立于练习；重要题失误综合分归零但保留实际正确数 |
| 数据/设置 | internal/storage/*.go、internal/desktop/{storage,practice_store,data_*,preferences}.go | 导入原子提交、单连接、串行任务、一致性备份、失败保留原文件 |
| 原生资源 | fonts.go、icons.go、important_animation.go、frosted.go | 字体/标志内嵌；动画仅在活动时请求下一帧 |
| 打包/发布 | build-preview.py、qa/、packaging/、.github/workflows/windows.yml | 发布白名单隔离用户库；固定安装 AppId；先测试后发布 |

## 模型和线程

domain.Question.Answer 和 domain.Response.Choice 的第 i 位表示原始 Options[i]。OptionOrder 是显示位置到原始索引的排列；历史/PDF 使用保存的映射。不要为了选项打乱直接重排题目内容。

app 字段在 UI 线程修改。后台先捕获不可变数据或持久服务，磁盘操作交给 libraryJobs，结果经 publish 返回。不要捕获跨帧 ui.Element；构建可能在同一帧重复执行，因此渲染函数不得无条件发起 I/O。数据库单连接使用时，查询游标必须关闭再发起下一次查询。

错题备注由 mistake_notes.go 管理，复用 response.Note 与 practice JSON。备注写入只更新该字段；答题更新保留数据库中的备注，避免队列等待期间的旧作答覆盖新笔记。UI 仅在保存成功后发布备注；practiceRevision 拦截重置／恢复后的旧回调。历史错题本捕获完整 response，后续编辑不改变已保存快照。

corners.go 保存独立的 Rounded 外观偏好，默认 false，兼容旧版 learning-preferences。cornerRadius 按组件标称短边计算半径并封顶 16 DIP；小标签、控件、卡片和模态窗口分别传入自身尺寸。圆形状态图案和 Windows 标题栏控件保持其语义形状；磨砂绘制在相同半径内裁切，避免矩形着色溢出。

## 解析规则扩展

先添加最小 CSV/XLSX 回归样例，说明原始单元格、期望标准题型/选项/答案和警告行。表头别名在 headerField，顶部说明在 schemaAt，答案解释在 normalizedChoice。增加规则前检查“选项序号”和“选项内容”同时合法但含义不同的情况，优先采用用户表格的显式说明。保持导入源文件只读。

## 数据保护

questions/practice 通过外键关联；settings 保存版本化偏好和历史快照。导入全部工作表使用一个事务，同名拒绝并回滚整个批次。快照使用 VACUUM INTO，包括已提交 WAL，完整性检查成功后发布目标文件；不要用普通复制替代活动 SQLite 备份。

安装版使用用户 LocalAppData，便携版保留 EXE 旁 data。安装器 AppId 固定，卸载不删除用户数据。修改迁移/恢复逻辑时必须覆盖已有目标、损坏源、WAL、失败回滚和保留原数据的测试。

## 验证与提交

开发启动使用 go run ./cmd/quesora。

在仓库根目录运行 `go tool mygo dev` 会使用 `go.mod` 中固定的 MyGo 工具。应用版本来自 `internal/buildinfo/version.go`，macOS 打包版本来自 `mygo.json`，发版时两者需与 Git 标签一致。CI 在 Apple Silicon runner 上进行原生窗口测试，并构建 arm64 与 x86_64 的 Universal DMG。当前发布包采用临时签名，Apple 公证需要 Developer ID。

在 Windows、CGO_ENABLED=0 下运行 go test ./... 和 go tool mygo vet .；python build-preview.py 会在隔离目录执行完整构建、资源和离屏检查。仅注释批次应保持去注释后的 Go AST 不变，不混入业务改动。

UI 回归使用 ui.NewTester 覆盖焦点、按键、重复帧和最小窗口；截图用于查看布局。实际窗口、Mica、输入法和真实题库验收由用户执行，不能用离屏通过替代。

构建安装器用 python build-preview.py --installer。qa/installer_smoke.py 仅允许在临时 GitHub Windows runner 执行，禁止用测试安装器操作开发者机器上的真实安装/数据库。已发布标签不可改写；修复应新建版本。

## 注释风格

类型与关键函数注释以名称开头，说明职责、输入含义、返回/失败约束及副作用。复杂算法说明选择原因和歧义边界，异步回调说明数据所有权。不要逐行复述语法、给简单绘制辅助函数堆砌注释，或为第三方未支持的功能写“已支持”。新增代码同步更新注释，过时说明随实现一并修改。

## 新增维护边界

数据恢复编排在 internal/desktop/data_restore.go 和 restore_ui.go，SQL、数据校验、快照和恢复事务均在 internal/storage：先生成只读快照验证，再保留恢复前备份，最后事务替换四张业务表，不在活动连接存在时直接替换 .db 文件。

更新服务在 internal/updater，界面编排在 internal/desktop/update_ui.go 和 update_runtime.go：公开元数据只决定候选，固定仓库/产物名/HTTPS 重定向名单和 SHA-256 均通过才允许安装；测试注入下载/进程替身。实际安装在用户确认后交给可见安装器，不在自动化测试中启动真实安装。版本、来源 URL、取消、限流和缓存被修改均需回归。

resources/icon-design.json 记录图标导出参数。qa/icons 使用用户提供的高分辨率原图，所有尺寸和标题栏均保留完整题卡、A/B/C/D、Q 气泡、颜色和布局，只等比缩放并裁切外部圆角，不重绘或按尺寸更换标志。执行 JSON 中的 export.command 同时重建 resources/icon.png、internal/assets/resources/app-icon.png 和 resources/icon-frames/，不要手动缩小已有 PNG。build-preview.py 在隔离目录重新生成全部帧，qa/winres 使用 NewIconFromImages 直接嵌入，不进行二次缩放；qa/verify_executable.py 对实际 PE 帧与导出 PNG 逐字节比较。

AI 维护边界：internal/ai/ai_provider.go 绑定五厂商官方 HTTPS 来源，禁止认证请求重定向，不记录服务原始错误或密钥；internal/ai/ai_config.go 和 ai_secret_windows.go 独立加密配置。ai_state.go 用任务世代拒绝取消后的迟到响应，短暂的配置原子写入不能取消。ai_tasks.go 先完整预览再事务入库，ai_grading.go 只更新练习记录，考试保持本地评分。Beta 默认关闭并在每个网络任务入口检查。

internal/desktop/appearance.go 将持久化外观选择与实时 dark 配色分开，MyGo OnUpdated 在 UI 线程同步系统变化，窗口关闭解除监听；学习设置版本 2 保留版本 1 的浅/深色选择。MyGo 固定 v0.10.0，升级前阅读其迁移指南并运行 migrate-ui 预览、mygo vet 和全部测试。

Windows 图标缓存：安装器给桌面/开始菜单快捷方式指定 icons/quesora-<version>.ico 并通知 Shell 刷新，不能只覆盖同一路径 EXE 后期待缓存失效。运行窗口创建后用 SetIcon 设置完整题卡 PNG；不修改用户原图或用简化 Q 替代小尺寸。qa/installer_smoke.py 在临时 runner 验证真实快捷方式的 IconLocation 和 ICO 内容，不在开发机安装/重装。

应用内更新公告维护在 internal/buildinfo/release_notes.json，以软件版本为键，由新到旧随 EXE 内置。新增发布说明时把它写到对应版本。本机已启动版本记录在 app_versions 表，恢复题库备份不会覆盖它。

预览通道更新由 update_feed.go 优先读取固定仓库的 releases.atom，仅接受本仓库合法 SemVer 标签链接，再用 HEAD 确认固定命名资产长度。订阅源或资产探测失败才使用 update.go 中的发布列表 API；不重试 403/429。UI 对成功检查缓存一分钟，保留候选和已校验文件；所有下载仍经官方 HTTPS 主机白名单与 SHA-256 检查。
正式通道仍通过 API 验证 release.prerelease 标记，因为 Atom 不携带该字段，不能只根据标签格式区分正式与预发布。

### 仓储与恢复边界

internal/storage.Store 拥有数据库连接、四张业务表、题库批量导入、练习/备注、原始设置及快照。桌面界面通过明确的方法调用，不直接执行 SQL；仅测试代码会额外打开临时数据库，注入旧版记录或故障。

Store.ReadState 返回纯数据 State。RestoreFrom 先校验结构/关联，再将私有快照的 State 交给业务校验回调；桌面层检查考试/错题本 JSON 和学习设置版本。校验回调不得写外部状态。通过后才生成恢复前备份，并在同一事务中替换四张表。源连接和游标在后续查询/事务前关闭，单连接仓储不会等待自己释放资源。

恢复结果由 restorableState 携带到 UI 线程；后台不创建 app、不加载字体，也不保存 ui.Context 或 ui.Element。UI 线程独占随机题序、当前题位置、临时作答和外观应用。没有学习设置的旧备份使用原有默认值，损坏或未知版本在覆盖前拒绝。


## 题目公式、配图与分享

internal/mathtext 解释 TeX 标记，MyGo 负责屏幕端文字基线。internal/diagram 解析原版图形配置和限于本地图元的 SVG。导入与 AI 同用配图校验，数据库仍使用题目的 Meta JSON。当前图形配置使用本地算术表达式和原生参数滑块，支持缩放和平移。任意 JavaScript、远程图像和完整 JSXGraph 运行期未包含。

PDF 通过原生图形适配器把公式与图形嵌入页面，普通文本仍然可选。试卷、答案以及分享图片均使用题目的初始图形视图，交互视图的缩放和滑块位置不会写回题库。

分享图的输入是题干、按当前顺序排列的选项和题干配图，生成过程不接收答题记录、正确答案或解析。离屏预览与下载共用同一张位图，PNG 文件使用唯一文件名。下载目录存储在 SQLite 设置中，默认使用系统下载文件夹。
