# 启动器界面性能与动效回归

耗时、GPU 忙时、视图重建次数和屏幕帧率是不同的指标。比较两个版本时，固定窗口尺寸、显示缩放、动画偏好、刷新率、清单和搜索结果，交错运行。不要通过关闭硬件加速、减少滚动距离或缩短动画来获得更好的数字。这些测试不测 Minecraft 游戏帧率、下载速度或磁盘扫描。

## 无网络的软件测试

从仓库根目录运行；两版使用相同的基准和迭代次数，至少各三轮，比较中位数和分配次数。

```sh
go test ./internal/nativeui -run '^$' -bench '^BenchmarkDiscoverScroll$' -benchtime=60x -benchmem -count=3
go test ./internal/nativeui -run '^$' -bench '^BenchmarkInstallVersionPageFrame$' -benchtime=120x -benchmem -count=3
go test ./internal/nativeui -run '^$' -bench '^BenchmarkInstallVersionFrameData$' -benchtime=200ms -benchmem -count=3
go test ./internal/nativeui -run '^$' -bench '^BenchmarkLoadingSpinnerOnHome$' -benchtime=10x -benchmem -count=3
go test ./internal/nativeui -run '^$' -bench '^BenchmarkAppViewSteadyFrame$' -benchtime=2000x -benchmem -count=3
```

- [发现页滚动](../internal/nativeui/discover_perf_test.go#L52)测 600 项内容、1536×1024 DIP 下的真实软件绘制，包括移入视口的卡片。分别查看 1×、1.5× 和筛选后的 1.5×。
- [安装页](../internal/nativeui/install_versions_filter_test.go#L86)分开报告两项：1500 个版本的**热筛选结果**，以及含外壳、控件与可见行的**整页重建**。使用热缓存的几纳秒不是一帧的成本；改变搜索、分类或清单必须得到正确的新结果。
- [首页加载图标](../internal/nativeui/loading_paint_test.go#L82)分别记录 `paints/sim-s` 和 `view-builds/sim-s`。保留约 30 次/仿真秒的可见绘制，同时让图标不引起整页重建。强制运行 `tt.Frame()` 的首页基准并不表示空闲窗口在绘制。

## 动画不是只看头尾两张图

[导航回归](../internal/nativeui/navigation_motion_test.go#L14)比较入场、中间和落位时的坐标、像素与点击。检查进入和返回、快速换目标、搜索或数据更新不重播、退出后焦点回到触发控件。系统和应用的“减少动态”都应保留，不要用测试设置代替用户偏好。

- 在正常模式，检查约 50–100 ms 处能看到过渡；动效中点击应作用于屏幕上的目标，而不是离场控件。
- 不要仅断言 `FramePending()`：它不能说明像素在变化，也不计算尚未到期的定时器。用多个时刻的画面/位置证实有中间帧，然后推进空闲时钟，检查没有额外重建。[加载可见性回归](../internal/nativeui/loading_paint_test.go#L19)另测绘制、裁剪和两种减少动态偏好。

## Windows 原生 GPU 验收

用可见且未最小化的原生硬件窗口，记录实际 GPU、窗口客户区、缩放、刷新率，开测前等待预热和初始动画结束。按 **PID 和 GPU 引擎** 读取 `Win32_PerfRawData_GPUPerformanceCounters_GPUEngine` 原始计数，两次采样之间同一 3D 引擎的 `ΔRunningTime / ΔTimestamp_Sys100NS × 100` 是本进程的忙时百分比。不要叠加 DWM、其他进程、其他 GPU 或不同引擎；0% → 0% 不定义改善倍数。

建议分别量：空闲、发现页 1200 DIP/s 滚动、已有结果仍显示加载图标，以及首页↔发现页、普通弹窗开↔关。后两项固定操作数和方向，每次切换之间留足落位时间；报告 `累计 GPU 忙毫秒 / 操作数` 和帧耗时 P95/P99，不把含 `present` 等待的总时间或引擎提交次数当成 GPU 时间或物理显示帧数。

### 2026-12-05 本机参考（不是跨机器承诺）

Windows、RTX 5070，原生窗口 1280×800 DIP、1×。当时从显示控制器读到 160 Hz，没有核对窗口所在输出的刷新率；软件基准为上述独立夹具。上轮发现页软件滚动从 29.78 降到 9.90 ms/帧（1×），从 49.54 降到 20.12 ms/帧（1.5×）。安装整页从 0.508 降到 0.362 ms/帧。

原生进程 3D 引擎：空闲 0% → 0%；滚动 2.363% → 2.324%；加载 0.382% → 0.326%。每版 28 次顶层换页，12.10 → 11.69 GPU ms/次；普通弹窗每版 28 次开或关，17.20 → 18.30 GPU ms/次。各硬件交互工况的样本范围有重叠，不能由此声称稳定降幅。顶层换页 P99（含呈现等待）9.0 → 15.5 ms，仍有长帧。**这些数据不支持整体快 100 倍或 GPU 降到 1/100。**

### 公共切页：如何复现顿挫

- **快速连点不同页面**：在前一页还没离场时连续换到第三、第四页。[像素回归](../internal/nativeui/navigation_blend_test.go#L12)每隔 48 ms 切换，用各页互不重叠的色块检查画面。修改前，第三页出现时第一张仍被合成；修改后只保留最近两张。新页仍按原方向滑入，旧页原位淡出，220 ms 交叉过渡不截短。测试还在每次过渡中点击，并检查不同页面不共享控件的局部状态。另有[途中点回原页的测试](../internal/nativeui/navigation_blend_test.go#L63)，用同一时刻的像素确认反向切换没有从零重播。
- **任务页的进入、替换和返回**：[用实际像素与边缘点击](../internal/nativeui/navigation_motion_test.go#L33)验证运动中的目标，而不是只读上次构建时记录的标签矩形。日志任务的离线夹具中，点击处理完、动画时钟继续推进时，壳层构建由 **14 次降至 2 次**：一次设置终点，一次在落位后发布无障碍坐标。中间帧继续绘制，不需要重新布局整个页面。在[完整安装页](../internal/nativeui/navigation_blend_test.go#L162)交替打开/关闭、预置 1500 版本的三轮软件基准中，整窗从 15 降到 11 次构建/次；完成一个仿真周期的中位耗时 102.63 → 101.93 ms，波动范围重叠，不能当作整窗速度提升。
- **实例内标签**：[完整窗口基准](../internal/nativeui/instance_tab_pacing_test.go#L61)使用一个已安装实例和各 48 项的模组、光影清单。仅把面板改成绘制时移动的候选，虽然每次切换从 16 次构建降到 11 次，软件完成整个仿真周期却从 235.2 ms 增至 266.4 ms，因此没有发布；保留了真实像素、点击命中回归与基准。
- **导航选中高亮**：[按钮点击测试](../internal/nativeui/elastic_pill_paint_test.go#L12)隔离了高亮与页面自身的动画。同一段 350 ms，前后都画出 **18 个不同时间点**，由高亮单独触发的后续整页构建由 **18 次降至 0**。0、67、150、350 ms 的软件截图前后逐字节相同。这个数字不代表真实整页切换没有其他构建。

```sh
go test ./internal/nativeui -run '^(TestRapidNavigationDrawsOnlyLastTwoPages|TestNavigationReversalContinuesTheVisibleBlend|TestPageArrival.*|TestTaskPageMotionPaintsWithoutRebuildingTheShell|TestElasticPill.*)$' -count=1
go test ./internal/nativeui -run '^$' -bench '^BenchmarkNavigationInstallTask$' -benchtime=8x -benchmem -count=3
```

### 公共切页：160 Hz 原生窗口对照

使用实际的 `goPage` 路由，在本机 RTX 5070、1280×800 DIP、1×、硬件加速、默认动效下测试。用交换链定位到 160 Hz 输出，用该输出的 DXGI 刷新序号和 QPC 确认每个刷新周期为 6.25 ms；另一显示器是 500 Hz，不能用全局 DWM 时钟代替。只纳入每次可见性抽样中窗口五个点都没有遮挡的轮次。同一输出刷新序号内的多个 Present ID **只计一个**有新内容提交的周期。采样可能漏过 ID，数据是观测间隔，不是像素差分、实际平均 FPS 或输入到光子的延迟。

连续切「实例首页 → 发现（600 项离线结果）→ 衣橱 → 任务（4 项）→ 实例首页」。每批四次输入，目标间隔 80 ms，观察至第四次输入后 220 ms；每版 28 批、112 次切换。先按每批取最长的更新间隔，再计算 P50/P95。

| 指标 | 修改前 | 修改后 |
| --- | ---: | ---: |
| 每批最长更新间隔 P50 / P95 | 43.75 / 75.00 ms | 6.25 / 18.75 ms |
| 每批观测到有新 Present ID 的刷新周期数（中位） | 16 | 71 |
| 到下一输入或观察窗结束仍未观测到新刷新 | 4 / 112 | 0 / 112 |
| 本进程 3D 引擎忙时 / 次切换 | 2.78 ms | 11.41 ms |

快切时更新明显更密，但并非更省 GPU；仍有超过一个刷新周期的间隔。修改后每批最后一次输入后的 270–340 ms 都没有新提交，未通过让静止窗口持续刷帧换取上述结果。

另测普通节奏：空实例首页与已有 600 项结果的发现页每 600 ms 互切，直接切换路由，排除网络和鼠标分发，用于比较渲染而非完整点击。两版各 28 次，前 220 ms 内最长更新间隔的 P95 为 **25.00 → 18.75 ms**，进程 GPU 忙时 **15.32 → 13.28 ms/次**；首次更新所在刷新区间相近，不能说所有入口首帧都加快。旧版一轮因部分遮挡被整轮排除，补测时同时运行了 Go 测试；只看补测前无遮挡的 14 次旧版样本，最长间隔 P95 同为 25.00 ms。

## 多实例：大量安装版本与大量游戏目录

对照的是上一轮 Windows 切页修复版的源码，两侧均使用同一份已加载的离线概览、相同画质和动画。分开测「一个游戏目录有很多版本」和「添加了很多游戏目录」，不使用个人游戏文件。以下整窗数据来自 [1280×800 软件夹具](../internal/nativeui/many_instances_perf_test.go#L55)：按旧/新/新/旧交错，每个进程每项两回合，每版取两轮均值。时间是一整个操作回合的墙钟时间，**不是帧耗时**。

| 整窗操作 | 上一版 | 多实例修复版 |
| --- | ---: | ---: |
| 256 个目录：鼠标展开目录菜单、等待落位、按 Esc 收起 | 166.23 ms；14.71 MB 分配 | 145.54 ms；4.56 MB 分配 |
| 一个目录有 256 个版本：上、下各滚动 480 DIP 并分别点选一次，每回合分配次数 | 207,056 | 154,524 |
| 同样的 256 个版本：首页 → 任务 → 首页 | 1,153.96 ms | 1,170.45 ms |

- [版本列表](../internal/nativeui/instance_list.go#L39)保留可见行虚拟化；[加载器选项](../internal/nativeui/instance_rail.go#L198)、重名副标题和分组只随当前目录内容、整合包信息或语言变动刷新，不随滚动或每次输入重做。512 个版本交替输入两个搜索词，单次**筛选数据准备**的分配由 2,068 次降为 2 次（[筛选回归与基准](../internal/nativeui/instance_filter_pacing_test.go#L27)）；不包括整窗绘制。
- [首页标题](../internal/nativeui/instance_hero.go#L88)、[发现页安装目标](../internal/nativeui/discover.go#L179)和[安装对话框](../internal/nativeui/install_dialog.go#L243)只取标题，不再为未显示的副标题遍历同一个 Minecraft 版本的其他实例。[行图标](../internal/nativeui/addon_icons.go#L198)直接使用已知目录的整合包状态。需要副标题的列表照常区分重名版本。[安装目标测试](../internal/nativeui/instance_header_perf_test.go#L46)在 256 个同版本实例下，单控件重建从 1,024 次分配降到 4 次，像素不变。
- [目录选择器](../internal/nativeui/instance_rail.go#L138)收起只取当前目录名，展开保留所有原生选项，仅给[可见行及键盘即将移入的区域](../internal/nativeui/select_widgets.go#L97)构建文字、图标和勾选。覆盖了滚轮快速换区、同名目录、更新名称、点选最后一项、键盘 Home/End，以及[读屏可达的 256/256 项](../internal/nativeui/root_picker_pacing_test.go#L78)。多实例首页在相同选中项落位后的新旧截图逐字节相同。

**原生复核的边界：** RTX 5070、160 Hz、硬件加速、128 个目录，活动目录有 128 个版本。每 600 ms 用实际列表定位并切换选中版本，每版 28 次，不模拟鼠标惯性或冷磁盘读取。派发后 220 ms 内每次操作的最长更新间隔中位数都是 **6.25 ms**，每次更新的不同刷新周期数中位都是 35。包含输入边界的最长间隔 P95 为 28.84 → 12.50 ms，但旧版两个长间隔都在第一轮开始；各轮等量剔除前两次则是 7.24 → 12.50 ms。因此可以确认菜单和筛选的重复工作减少，不能据此宣称持续帧率提高，或冷启动扫描变快。

```sh
go test -tags=mygo_noinspector ./internal/nativeui -run '^(TestManyInstancesHomeRoundTrip|TestRootPicker.*|TestInstanceSearch.*|TestInstallTargetDoesNotFormatInvisibleVersions)$' -count=1
go test -tags=mygo_noinspector ./internal/nativeui -run '^$' -bench '^BenchmarkManyInstances' -benchtime=2x -benchmem
go test -tags=mygo_noinspector ./internal/nativeui -run '^$' -bench '^BenchmarkInstanceSearchRows$' -benchtime=80x -benchmem -count=3
```
