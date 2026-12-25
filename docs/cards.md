# MediaHub 任务索引

双击仓库根目录的「开始学习.cmd」，或用 `python study.py G1.3` 只看一个问题。先猜一句，读一次调用和一个判断，再做一个动作。看不懂可直接看示范，次日用换例独立检验。AI 跑验收，学习者判断证据是否足够。

卡面分钟是初始估计。查 API 用 `python study.py --quick logrus`，找卡用 `python study.py --find caller`。依据相对 `mediahub_src`，Git 范围相对练习仓库。下文的行号取自每卡检查链接，人工观察用「-」表示。

- **01 · Gin 与首页**  [G0](#g0) [G1.1](#g1-1) [G1.2](#g1-2) [G1.3](#g1-3) [G1.4](#g1-4) [G2.1](#g2-1) [G2.2](#g2-2) [G3](#g3)
- **02 · 上传前置与 Gin 回归**  [I1](#i1) [I2](#i2) [U1](#u1) [G4.1](#g4-1) [G4.2](#g4-2) [G5](#g5)
- **03 · 配置**  [C1](#c1) [C2](#c2)
- **04 · Logrus**  [L0](#l0) [L1](#l1) [L2](#l2) [L3](#l3) [L4](#l4) [L5](#l5) [L6](#l6)
- **05 · 错误与身份**  [E1](#e1) [E2](#e2) [A1](#a1) [A2](#a2)
- **06 · 上传和 COS**  [U2](#u2) [U3](#u3) [U4](#u4) [U5](#u5)
- **07 · gRPC**  [R1](#r1) [R2](#r2) [R3](#r3) [R4](#r4) [R5](#r5) [R6](#r6)
- **08 · 浏览器**  [F1](#f1) [F2](#f2) [F3](#f3)
- **09 · 数据库辅助包**  [D1](#d1) [D2](#d2) [D3](#d3)
- **10 · 短链服务端**  [S1](#s1) [S2](#s2) [S3](#s3) [S4](#s4) [S5](#s5) [S6](#s6) [S7](#s7) [S8](#s8)
- **11 · 部署与复盘**  [P1](#p1) [P2](#p2) [P3](#p3)
- **条件扩展**  [X1](#x1)

<a id="g0"></a>

## G0 框架基线

01 · Gin 与首页 · 15 分钟 · AI 隔离实验

- **场景**　项目要支持浏览器预检。先建立没有任何项目设置时的对照。
- **链路**　测试发 OPTIONS /probe → 裸 Gin 匹配 → 记录首个响应
- **先猜**　只注册了 GET，又没有同名文件。OPTIONS 会得到 204、404 还是 405？

<details><summary>卡住时看一条提示</summary>

- **提示**　同一路径可以有不同方法。这里只看框架默认设置。

</details>

<details><summary>猜完再看 · 测试原文第 31,34,36-37 行与本次动作</summary>

- **读行**　31,34,36-37
- **定位**　34/31,36
- **读法**　第 31 行最后两项是期望状态和跳转地址。34 行发请求，36 行比较。这里得到 404。
- **起手**　在基线表里圈出同一路径的 GET 和 OPTIONS 两行。
- **止步**　看完这一对就停。跨域头留给 G2.1。

- **第一步**　看 docs/baseline.md 的结论，区分 Gin 默认行为与项目设置。AI 负责探针。
- **速查**　gin.New 不带项目中间件。httptest.NewRecorder 记录首个响应，ServeHTTP 不跟随重定向。
- **验收**　裸 Gin 在无对应文件时 OPTIONS 为 404。加全局 Cors 后才是 204。对照 docs/baseline.md 的 7 组结果。
- **判断**　为什么不能直接按 REST 习惯写 405？
- **依据**　`mediahub/main.go:39-54`
- **检查**　`python study.py G0 --check` · [测试](../testdata/acceptance/probe/G0_test.go)
- **Git 范围**　`docs/baseline.md`
- **提交建议**　`test(gin): 对照框架默认行为`
- **下一卡**　[G1.1](#g1-1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　同路径改发 POST，默认会得到 405 吗？

<details><summary>对照理由</summary>

- **核对**　在本实验条件下仍是 404。看第 29 行，不能把其他框架的默认值搬来。

</details>
</details>

<a id="g1-1"></a>

## G1.1 让探活返回空响应

01 · Gin 与首页 · 15 分钟 · AI 验收

- **场景**　部署探针只想知道服务能否响应，不需要首页数据。
- **链路**　探针 GET /health → Setup 注册的处理器 → 状态码与正文长度
- **先猜**　同样返回 200，写入 {} 和只写状态能通过同一个检查吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　把响应分成状态和字节两栏。

</details>

<details><summary>猜完再看 · 测试原文第 15-17,19-23 行与本次动作</summary>

- **读行**　15-17,19-23
- **定位**　17/22
- **读法**　ServeHTTP 模拟一次请求，rec 是记录器。19 行查 200，22 行还要求 0 字节。{} 有两个字节。
- **起手**　只给传入的引擎挂一条 GET，暂时不启动端口。
- **止步**　收到第一个空响应就够了。外部进程另验。

- **第一步**　在 pkg/router.Setup 里为传入的引擎注册探活，暂不处理首页和上传。
- **速查**　gin.Engine.GET(path, handler) 绑定路径和方法。gin.HandlerFunc 接收 *gin.Context。c.Status 只设置状态码。
- **验收**　匿名 GET /health 得到 200，响应体 0 字节。
- **判断**　返回 {} 和空响应体有哪些区别？
- **依据**　`mediahub/main.go:42`
- **检查**　`python study.py G1.1 --check` · [测试](../testdata/acceptance/pkg/router/G1.1_test.go)
- **Git 范围**　`pkg/router/router.go go.mod go.sum`
- **提交建议**　`feat(router): 注册空响应探活`
- **下一卡**　[G1.2](#g1-2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　只写一个换行能过吗？

<details><summary>对照理由</summary>

- **核对**　不能。换行仍然占字节，第二个条件会失败。

</details>
</details>

<a id="g1-2"></a>

## G1.2 拼出两条业务路由

01 · Gin 与首页 · 20 分钟 · AI 验收

- **场景**　前端首页和上传按钮共用 /api/v1，但触发不同操作。
- **链路**　浏览器方法与路径 → Setup 路由表 → 对应处理器
- **先猜**　把上传注册成 GET，路径完全一样，哪一项会被报告缺失？

<details><summary>卡住时看一条提示</summary>

- **提示**　路由表中唯一标识由两段拼成。

</details>

<details><summary>猜完再看 · 测试原文第 13-15,24-25,27-31 行与本次动作</summary>

- **读行**　13-15,24-25,27-31
- **定位**　29/13,15,24,25
- **读法**　15 行用方法加路径找键。会缺 POST /api/v1/file/upload。29 行还真的发了请求，排除几类不可达结果。
- **起手**　先写出首页与上传各一行完整的方法和路径，再接到组。
- **止步**　先证明可达。首页数据留到 G3，图片处理留到 G4。

- **第一步**　在 Setup 分开公共前缀和版本前缀，再挂上首页与上传两个处理器。
- **速查**　Engine.Group 返回 *gin.RouterGroup。子组路径相对父组。Routes() 返回 Method、Path、Handler。ServeHTTP 再测实际分发。
- **验收**　仅有两条业务路由，GET /api/v1/home 和 POST /api/v1/file/upload。保留探活，可有根页。先让对应处理器可达。
- **判断**　为何只看状态码不能证明走到了目标处理器？
- **依据**　`mediahub/routers/routers.go:8-12`
- **检查**　`python study.py G1.2 --check` · [测试](../testdata/acceptance/pkg/router/G1.2_test.go)
- **Git 范围**　`pkg/router controller` · 示例 `pkg/router/router.go`
- **提交建议**　`feat(router): 按版本注册首页和上传`
- **下一卡**　[G1.3](#g1-3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　POST 到上传得到 400，单凭这项能说注册错了吗？

<details><summary>对照理由</summary>

- **核对**　不能。空上传可以被业务拒绝。需看路由表和处理器是否进入。

</details>
</details>

<a id="g1-3"></a>

## G1.3 根页和静态资源

01 · Gin 与首页 · 25 分钟 · AI 验收

- **场景**　访问网站时先拿根页，再请求 HTML 引用的静态文件。
- **链路**　GET 路径 → 显式根路由或静态目录 → 内容或缺失状态
- **先猜**　把所有未知路径都返回首页，/missing/deep 会通过吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　区分地址栏的 / 和一个不存在的资源。

</details>

<details><summary>猜完再看 · 测试原文第 25-26,37,40-42 行与本次动作</summary>

- **读行**　25-26,37,40-42
- **定位**　40/37,41
- **读法**　37 行把路径、状态和内容放在一起。未知路径要求 404，40 行发请求，41 行按表核对。
- **起手**　先只让 / 读到临时目录提供的 index.html。
- **止步**　不研究前端路由模式。测试没有规定 404 正文。

- **第一步**　在 pkg/router.Setup 中分开处理 GET / 和未匹配路径。静态目录为 ./www，AI 验收时提供临时文件。
- **速查**　http.ServeFile 发送指定文件。http.FileServer(http.Dir(dir)) 按 URL 找文件。NoRoute 接收未匹配请求。gin.WrapH 可把 http.Handler 接入 Gin。
- **验收**　GET / 显式注册并读 index.html，已有 asset.txt 返回内容，未知深路径 404。
- **判断**　若把所有未知路径都交给首页，哪个错误会被掩盖？
- **依据**　`mediahub/main.go:46-52`
- **检查**　`python study.py G1.3 --check` · [测试](../testdata/acceptance/pkg/router/G1.3_test.go)
- **Git 范围**　`pkg/router` · 示例 `pkg/router/router.go`
- **提交建议**　`feat(router): 区分根页与静态兜底`
- **下一卡**　[G1.4](#g1-4)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　根页碰巧能靠静态兜底返回相同内容就够吗？

<details><summary>对照理由</summary>

- **核对**　还要显式注册 GET /。路由表会单独检查这一点。

</details>
</details>

<a id="g1-4"></a>

## G1.4 让启动程序复用同一引擎

01 · Gin 与首页 · 20 分钟 · AI 验收

- **场景**　单独验证 Setup 之后，还要确认启动时拿到的引擎挂了它。
- **链路**　main 构造引擎 → newEngine → 路由 → 探针
- **先猜**　如果 newEngine 造出空引擎，之前的 Setup 测试还绿，哪个请求会先暴露问题？

<details><summary>卡住时看一条提示</summary>

- **提示**　分别找测试和 main 各从哪里拿引擎。

</details>

<details><summary>猜完再看 · 测试原文第 9-14,16-20,29-43 行与本次动作</summary>

- **读行**　9-14,16-20,29-43
- **定位**　29/36,37,39,40,42,43
- **读法**　9 行直接取启动用构造器。循环先请求 /health，空引擎无法给出空 200。
- **起手**　沿 main 找到传给监听函数的对象，只确认它来自哪次构造。
- **止步**　构造测试不监听端口。另用实际启动探活核对 main。

- **第一步**　在 cmd/main.go 分离引擎构造和监听。默认由 newEngine() 返回装配好路由的 *gin.Engine，main 负责启动。
- **速查**　gin.Default 附带 Logger 和 Recovery。Run 启动的引擎需经过同一条 Setup 路径。
- **验收**　实际启动后 /health 返回 200 空体，保留根页和两条业务路由，无示例路由。
- **判断**　独立 Setup 测试通过后，主程序仍能出什么错？
- **依据**　`mediahub/main.go:38-57`
- **检查**　`python study.py G1.4 --check` · [测试](../testdata/acceptance/cmd/G1.4_test.go)
- **Git 范围**　`cmd` · 示例 `cmd/main.go`
- **提交建议**　`refactor(cmd): 复用已测试的路由装配`
- **下一卡**　[G2.1](#g2-1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　main 另起一个空引擎，但 newEngine 正确，眼前测试会发现吗？

<details><summary>对照理由</summary>

- **核对**　不会。它只调用 newEngine，所以还需要进程外请求。

</details>
</details>

<a id="g2-1"></a>

## G2.1 全局 CORS 和预检

01 · Gin 与首页 · 25 分钟 · AI 验收

- **场景**　浏览器在跨域上传前可能先问服务是否允许。还有客户端会直接发 OPTIONS。
- **链路**　OPTIONS 和 Origin 请求头 → 全局 Cors → 状态与允许头
- **先猜**　向 /missing 发不带 Origin 的 OPTIONS，会收到什么状态和跨域头？

<details><summary>卡住时看一条提示</summary>

- **提示**　先分开考虑是否结束请求、是否写跨域头。

</details>

<details><summary>猜完再看 · 测试原文第 20-26,29-34 行与本次动作</summary>

- **读行**　20-26,29-34
- **定位**　25/26,30,31,33
- **读法**　25 行发请求。26 行对所有预检要空 204，30 行把无 Origin 的期望头值设为空。
- **起手**　先处理 OPTIONS 的结束路径，再检查有无 Origin 的差别。
- **止步**　这里只复现项目响应。不能据此推断浏览器一定放行带凭据请求。

- **第一步**　实现 middleware.Cors()，在注册路由前全局挂载。分开处理响应头与预检短路。
- **速查**　c.GetHeader 读输入，c.Header 写响应。c.AbortWithStatus 停后续处理器，return 结束当前函数。通配来源与凭据组合只记录兼容行为。
- **验收**　有 Origin 才返回契约中的五个跨域头。所有预检空体 204，普通请求继续。全局覆盖探活、业务及未知路径。
- **判断**　为何同一请求用浏览器和 httptest 观察可能不同？
- **依据**　`mediahub/middleware/cors.go:8-24`
- **检查**　`python study.py G2.1 --check` · [测试](../testdata/acceptance/pkg/router/G2.1_test.go)
- **Git 范围**　`middleware pkg/router` · 示例 `middleware/cors.go pkg/router/router.go`
- **提交建议**　`feat(cors): 覆盖全局预检`
- **下一卡**　[G2.2](#g2-2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　带 Origin 的 GET /health 也会被截成 204 吗？

<details><summary>对照理由</summary>

- **核对**　不会。普通 GET 继续到探活，得到 200 并有允许来源头。

</details>
</details>

<a id="g2-2"></a>

## G2.2 验证中间件顺序

01 · Gin 与首页 · 15 分钟 · AI 验收

- **场景**　预检应当省掉后续身份调用，即便状态看起来正确也要看有没有多做事。
- **链路**　请求 → Cors → 计数中间件 visited → 终点 handled
- **先猜**　OPTIONS 最后是 204，但 visited 是 1，算通过吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　计数器在进入那一层时就加一。

</details>

<details><summary>猜完再看 · 测试原文第 14-18,21-22 行与本次动作</summary>

- **读行**　14-18,21-22
- **定位**　17/21
- **读法**　第 17 行走整条链。预检要求两个计数都为 0，visited 为 1 已说明进入后续层。
- **起手**　只比较 GET 和 OPTIONS 的两个计数，不改实现。
- **止步**　此处是计数替身，真实身份链在 A2。

- **第一步**　随 G2.1 一起交给 AI 验收。看普通请求与预检是否进入下一层，无需另写代码。
- **速查**　c.Next() 执行余下链，返回后还能做收尾。Abort 阻止后续处理器。仅从中间件 return 不能代替 Abort。
- **验收**　普通请求后续层和终点各一次，预检都是零次。真实用户中心在 A1，整机装配在 A2。
- **判断**　如何证明后续层没被调用，即使最终状态恰好是 204？
- **依据**　`mediahub/main.go:40-44`
- **检查**　`python study.py G2.2 --check` · [测试](../testdata/acceptance/middleware/G2.2_test.go)
- **Git 范围**　`testdata/acceptance/middleware/G2.2_test.go`
- **提交建议**　`test(cors): 验证预检停止后续处理器`
- **下一卡**　[G3](#g3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　GET 的 visited 为 1、handled 为 0，说明什么？

<details><summary>对照理由</summary>

- **核对**　到过第二层，却没到终点。GET 应各一次。

</details>
</details>

<a id="g3"></a>

## G3 首页随机抽样

01 · Gin 与首页 · 35 分钟 · AI 验收

- **场景**　浏览器打开首页，需要轮播区和两列图片。后端从项目预备的两批候选地址挑选，浏览器只收地址。
- **链路**　GET /api/v1/home 无请求体 → 首页处理器挑地址 → JSON 给前端渲染
- **先猜**　images1 和 images2 每列内部都不重复，但一张图同时出现在两列。这一轮会通过吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　banners 是轮播。画两个 5 格的列表，观察第二列是否沿用第一列的已选记录。

</details>

<details><summary>猜完再看 · 测试原文第 16-18,21-27,30-34 行与本次动作</summary>

- **读行**　16-18,21-27,30-34
- **定位**　16/23,31,34
- **读法**　16 行的 nil 是空请求体。两列沿用 pictures，第二次遇到同一地址会命中 seen。轮播单独计数。测试没有提供候选池。
- **起手**　用纸上的 10 个编号模拟一次选择再分两列。随后才把编号换成候选地址。
- **止步**　不用下载图片或研究随机分布。固定 13 个不同字符串也可能通过，还需核对池来源和抽样实现。

- **第一步**　先确认 JSON 的三个字段。对照两个候选池和前端读取位置，再做无放回抽样。
- **速查**　rand.Perm(n) 给出一组不重复下标，切片共享底层数组。json 标签决定字段拼写。不要把某个随机顺序写死，也不用下载图片。
- **验收**　多次请求每次均为 3、5、5。后两组合计 10 张不重复。另核对来自 29 和 30 条候选池，使用自建样本须记录差异。
- **判断**　为什么分别抽两次 5 张可能错？
- **依据**　`mediahub/controller/home.go:80-118`
- **检查**　`python study.py G3 --check` · [测试](../testdata/acceptance/pkg/router/G3_test.go)
- **Git 范围**　`controller pkg/router` · 示例 `controller/home.go`
- **提交建议**　`feat(home): 按契约返回首页图片`
- **下一卡**　[I1](#i1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　每列都从完整图片池独立抽 5 个不同下标，能保证合起来不重复吗？

<details><summary>对照理由</summary>

- **核对**　不能。两次都可能取到同一下标。候选值互异时先取 10 个不同下标再分组即可。

</details>
</details>

<a id="i1"></a>

## I1 用接口替换上传实现

02 · 上传前置与 Gin 回归 · 20 分钟 · AI 验收

- **场景**　上传处理器要能换掉云存储，在本机模拟失败。
- **链路**　调用方交给 Storage 一段字节 → Upload → 地址和错误
- **先猜**　替身确实读到了 abc，随后返回错误。调用者还能把一个非空地址当作本次成功吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　读到输入、成功写入是两件事。

</details>

<details><summary>猜完再看 · 测试原文第 28-33 行与本次动作</summary>

- **读行**　28-33
- **定位**　32/33
- **读法**　31 行把替身赋给接口。32 行调用，33 行要求失败时地址为空且能认出原错误。
- **起手**　从调用行写出方法的输入和返回类型，先只定义接口。
- **止步**　替身展示契约，没连接 COS。

- **第一步**　从上传调用方推导 pkg/storage 中 Storage 的方法签名，保留原始字节和错误。
- **速查**　io.Reader 只承诺 Read。接口按方法集合隐式满足。指针接收者通常需要传指针。errors.Is 能判断预设错误。
- **验收**　接口满足编译期约束。成功替身收到 abc，失败替身保留原始错误。此卡只证明接口可替换。
- **判断**　为什么 Storage 不需要认识 COS？
- **依据**　`mediahub/pkg/storage/storage.go:5-7`
- **检查**　`python study.py I1 --check` · [测试](../testdata/acceptance/pkg/storage/I1_test.go)
- **Git 范围**　`pkg/storage` · 示例 `pkg/storage/storage.go`
- **提交建议**　`feat(storage): 定义上传能力`
- **下一卡**　[I2](#i2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　只有方法名相同，返回值少了 error，可以换进来吗？

<details><summary>对照理由</summary>

- **核对**　不能。Go 接口要求完整方法签名匹配，赋值时就会失败。

</details>
</details>

<a id="i2"></a>

## I2 分清工厂与存储对象

02 · 上传前置与 Gin 回归 · 15 分钟 · AI 验收

- **场景**　连续上传两次，需要分清创建对象与对象执行上传各发生几次。
- **链路**　处理器 → 工厂 CreateStorage → 返回的 Storage.Upload → 每次各自结果
- **先猜**　第一次成功、第二次失败，第二次能沿用第一次的 ok 吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　把两轮的对象、结果各画一行。

</details>

<details><summary>猜完再看 · 测试原文第 19-23,29-33,37 行与本次动作</summary>

- **读行**　19-23,29-33,37
- **定位**　32/33
- **读法**　32 行先创建再上传。第二个对象失败时地址为空，37 行要求创建两次、每个对象各上传一次。
- **起手**　只写工厂返回的那个类型，检查它能否接上 I1 的调用。
- **止步**　这是测试工厂的行为，没有规定所有生产工厂都要新分配对象。

- **第一步**　在 pkg/storage 定义 StorageFactory，把创建存储对象与上传动作分开。
- **速查**　CreateStorage 的返回类型也是方法签名的一部分。返回具体指针的方法不会自动匹配返回接口的方法。
- **验收**　工厂两次创建，每个对象各上传一次。第二次失败不泄漏上次 URL。
- **判断**　工厂和上传动作各自应该记录什么？
- **依据**　`mediahub/pkg/storage/storage.go:9-11`
- **检查**　`python study.py I2 --check` · [测试](../testdata/acceptance/pkg/storage/I2_test.go)
- **Git 范围**　`pkg/storage` · 示例 `pkg/storage/storage.go`
- **提交建议**　`feat(storage): 定义存储工厂`
- **下一卡**　[U1](#u1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　工厂被调用两次，两个上传却都落在第一个对象，哪个数字暴露问题？

<details><summary>对照理由</summary>

- **核对**　两个对象的 calls 会是 2 和 0，偏离各一次的判据。

</details>
</details>

<a id="u1"></a>

## U1 识别图片和摘要

02 · 上传前置与 Gin 回归 · 25 分钟 · AI 验收

- **场景**　请求里给的是字节流，上传前先检查内容能否解码，后面还要读同一份数据。
- **链路**　文件内容 → IsImage 读流 → 有效性判断 → 后续摘要与上传
- **先猜**　完整 PNG 只保留前三个字节，文件名仍是 .png，应该放行吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　文件名没有作为参数传给 IsImage。

</details>

<details><summary>猜完再看 · 测试原文第 7-9,27,32-33,36 行与本次动作</summary>

- **读行**　7-9,27,32-33,36
- **定位**　27/32
- **读法**　27 行先在内存编码。32 行给完整和截断数据各建一个 reader，要求前者通过、后者拒绝。
- **起手**　拿完整与截断内容各走一次校验，再确认下游从哪里重新读。
- **止步**　测试包导入了编解码器，会顺带注册格式。单测通过后还要核对实际程序的依赖和预制图片。

- **第一步**　在 pkg/utils 实现 IsImage 和 MD5，留意 image.Decode 消费 reader 后的读取位置。
- **速查**　空白导入注册解码器。测试导入编码器也会注册，需另查生产导入。bytes.NewReader 可重新从字节起点读取。md5.Sum 返回数组，%x 只在命名时用。
- **验收**　GIF、JPEG、PNG 可解码。文本和截断输入失败。MD5(abc) 原始长度 16，十六进制 900150983cd24fb0d6963f7d28e17f72。
- **判断**　为什么 .jpg 文件名不能证明内容类型？
- **依据**　`mediahub/pkg/utils/imge.go:1-16`
- **检查**　`python study.py U1 --check` · [测试](../testdata/acceptance/pkg/utils/U1_test.go)
- **Git 范围**　`pkg/utils` · 示例 `pkg/utils/image.go pkg/utils/md5.go`
- **提交建议**　`feat(utils): 按内容识别图片并计算摘要`
- **下一卡**　[G4.1](#g4-1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　删掉生产入口的 PNG 解码器导入，测试仍有 png.Encode，单测绿能说明线上一定识别吗？

<details><summary>对照理由</summary>

- **核对**　不能。测试引入的 image/png 也会注册解码器。需要在没有测试导入的进程中验证。

</details>
</details>

<a id="g4-1"></a>

## G4.1 先挡住无效上传

02 · 上传前置与 Gin 回归 · 25 分钟 · AI 验收

- **场景**　上传按钮提交 multipart 表单。服务端必须先决定有没有可处理的图片。
- **链路**　POST /api/v1/file/upload → 取 file 字段 → 解码校验 → HTTP 响应
- **先猜**　字段叫 file，文件叫 photo.png，内容却是普通文本。客户端会拿到什么？

<details><summary>卡住时看一条提示</summary>

- **提示**　字段名、文件名、内容分成三件事。

</details>

<details><summary>猜完再看 · 测试原文第 15,19,23,30-35 行与本次动作</summary>

- **读行**　15,19,23,30-35
- **定位**　33/34
- **读法**　23 行写入文本。33 行走 Setup 注册的路由，34 行要 400 和 {}。
- **起手**　先只处理取不到 file 时怎样结束，再试伪图片。
- **止步**　这条断言没有计数下游。还要看 return 或实际调用次数。

- **第一步**　从 multipart 字段 file 入手，只走到校验失败为止。
- **速查**　FormFile 返回文件头和错误。Open 后安排关闭。读取内容后再判断是否为图片。
- **验收**　缺字段、错字段或伪装成 PNG 的文本均返回 400 和 {}。失败后无下游调用。
- **判断**　哪个步骤失败后必须立即返回？
- **依据**　`mediahub/controller/file.go:35-62`
- **检查**　`python study.py G4.1 --check` · [测试](../testdata/acceptance/pkg/router/G4.1_test.go)
- **Git 范围**　`controller pkg/router` · 示例 `controller/file.go`
- **提交建议**　`feat(upload): 拒绝缺失文件与无效内容`
- **下一卡**　[G4.2](#g4-2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　合法 PNG 放到 other 字段，能走正常上传吗？

<details><summary>对照理由</summary>

- **核对**　不能。调用方约定字段是 file。现有 other 用例放的是文本，合法图片属于换例。

</details>
</details>

<a id="g4-2"></a>

## G4.2 存储失败必须停止

02 · 上传前置与 Gin 回归 · 30 分钟 · AI 验收

- **场景**　图片已通过校验。存储负责给出长地址，短链服务要拿这个地址才能工作。测试用两个可计数的替身。
- **链路**　表单 → 上传处理器 → 工厂创建存储 → 上传 → 短链 → 响应
- **先猜**　存储已经尝试上传但报错。创建、上传、短链三次计数各是多少？

<details><summary>卡住时看一条提示</summary>

- **提示**　逐条问下一步要用哪个返回值。s 记录创建和上传，send 被调用才增加短链次数。

</details>

<details><summary>猜完再看 · 测试原文第 58-64,82,98-102,105 行与本次动作</summary>

- **读行**　58-64,82,98-102,105
- **定位**　98/58,59,101
- **读法**　58 行最后的 0 是预期短链次数。64 行每次调用都会加一。82 行接入替身。101 行要求创建 1、上传 1、短链 0，同时 HTTP 500。
- **起手**　只画出上传返回错误的那条边，在处理器里找到必须结束的地方。
- **止步**　先不接 COS 和 RPC。这里直接挂 studyUpload，无法证明 Setup 注入了可用的真实依赖。

- **第一步**　让上传处理器接收存储工厂和短链调用。先处理存储失败，成功路径留到 U2。默认签名见 docs/interfaces.md，AI 适配其他设计。
- **速查**　path.Ext 保留大小写。MD5 字节给存储，十六进制给文件名。每次消费后重建 reader。
- **验收**　内容是 PNG，扩展名保留 .JPG。匿名与用户 7 的目标目录不同。上传失败返回 500 和 {}，短链调用零次。
- **判断**　如何证明请求没有到短链？
- **依据**　`mediahub/controller/file.go:63-76`
- **检查**　`python study.py G4.2 --check` · [测试](../testdata/acceptance/controller/G4.2_test.go)
- **Git 范围**　`controller pkg/router` · 示例 `controller/file.go`
- **提交建议**　`feat(upload): 存储失败时终止处理`
- **下一卡**　[G5](#g5)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　把用户从匿名换成 ID 7，存储仍失败，哪一项要变？

<details><summary>对照理由</summary>

- **核对**　目标目录变。次数仍为 1、1、0，响应仍为 500 和 {}。

</details>
</details>

<a id="g5"></a>

## G5 检查 Gin 组合行为

02 · 上传前置与 Gin 回归 · 25 分钟 · AI 验收

- **场景**　客户端多写了一个斜杠，跟随跳转后可能掩盖服务第一次的回复。
- **链路**　方法和路径 → Setup 引擎 → 首响应状态与 Location
- **先猜**　POST /api/v1/file/upload/ 的第一次响应会直接给出上传结果吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　先遮住客户端的自动跳转。

</details>

<details><summary>猜完再看 · 测试原文第 19-22,25-27 行与本次动作</summary>

- **读行**　19-22,25-27
- **定位**　25/21,26
- **读法**　25 行只请求一次。21 行给 POST 的期望为 307，Location 去掉末尾斜杠。
- **起手**　把 GET 和 POST 两个带斜杠的样本各读一遍。
- **止步**　没有向规范路径发送有效图片。上传链还要独立验证。

- **第一步**　随 G4.2 交给 AI 做 Gin 阶段回归。关注重定向和静态文件兜底，无需另写代码。
- **速查**　Location 标明重定向目标，客户端自动跳转时看到的可能是最后一次响应。
- **验收**　错误方法无同名静态资源时 404。GET 尾斜杠 301，POST 307，指向规范路径。回看 G1.4 启动证据。
- **判断**　什么条件下错误方法的结果不一定是 404？
- **依据**　`mediahub/main.go:40-52`
- **检查**　`python study.py G5 --check` · [测试](../testdata/acceptance/pkg/router/G5_test.go)
- **Git 范围**　`testdata/acceptance/pkg/router/G5_test.go`
- **提交建议**　`test(gin): 核对装配和边界矩阵`
- **下一卡**　[C1](#c1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　换成 GET /api/v1/home/，仍是 307 吗？

<details><summary>对照理由</summary>

- **核对**　是 301，跳转到 /api/v1/home。

</details>
</details>

<a id="c1"></a>

## C1 加载临时配置

03 · 配置 · 30 分钟 · AI 验收

- **场景**　应用启动时读取配置，已有调用者可能仍持有上一次拿到的指针。
- **链路**　临时 YAML → InitConfig → GetConfig → 先后两个调用者
- **先猜**　从 8100 重载为 8101，第一次保存的指针现在应看到哪个端口？

<details><summary>卡住时看一条提示</summary>

- **提示**　画两个时间点，分清替换指针和原地修改。

</details>

<details><summary>猜完再看 · 测试原文第 19-24,27-30 行与本次动作</summary>

- **读行**　19-24,27-30
- **定位**　23/27
- **读法**　23 行取当前配置。27 行同时排除复用同一个指针和改掉旧端口，旧值仍为 8100。
- **起手**　只用虚构端口，先让一份临时配置能稳定读出。
- **止步**　暂不研究热更新线程和真实配置。

- **第一步**　定义 Config 字段和加载入口，分开处理读取、解析与替换当前配置。只用虚构数据。
- **速查**　Viper v1.19.0。viper.New() 隔离实例，SetConfigFile 指定文件，SetConfigType 指定无后缀类型。ReadInConfig 读入，Unmarshal 映射结构体。mapstructure 控制别名。
- **验收**　六组字段正确。带扩展名和显式 yaml 都能加载，同一配置重复读指针相同，重载后旧值不变。
- **判断**　缺少字段、类型错误和文件损坏应如何区分？
- **依据**　`mediahub/pkg/config/config.go:8-67`
- **依赖**　按需由学习者在模块根执行 `go get github.com/spf13/viper@v1.19.0`，已满足时跳过，检查依赖差异。
- **检查**　`python study.py C1 --check` · [测试](../testdata/acceptance/pkg/config/C1_test.go)
- **Git 范围**　`pkg/config go.mod go.sum` · 示例 `pkg/config/config.go`
- **提交建议**　`feat(config): 加载分组配置`
- **下一卡**　[C2](#c2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　没有重载，连续 GetConfig 两次应该是两个指针吗？

<details><summary>对照理由</summary>

- **核对**　同一份指针。重载才替换当前对象。

</details>
</details>

<a id="c2"></a>

## C2 验证启动失败

03 · 配置 · 20 分钟 · AI 验收

- **场景**　坏配置可能让进程提前终止，需要从进程外看到启动结果。
- **链路**　临时文件 → 子进程 InitConfig → 父进程收退出状态与输出
- **先猜**　缺少 port 字段与写成 invalid，都会让进程退出失败吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　把字段缺失和字段类型不合法拆开。

</details>

<details><summary>猜完再看 · 测试原文第 12-16,19,26-30,35-36 行与本次动作</summary>

- **读行**　12-16,19,26-30,35-36
- **定位**　28/14,29,30,35
- **读法**　28 行收子进程结果。缺字段读取为 0，非法类型要非零退出并有诊断信息。
- **起手**　只对照两个输入的退出状态和输出，不改加载器。
- **止步**　配置能解析不能证明服务已监听。

- **第一步**　随 C1 交给 AI 验收配置失败路径，确认哪些错误会终止进程。
- **速查**　标准库 log.Fatal 调用 os.Exit，不能用 recover 捕获。
- **验收**　缺文件、损坏语法、非法端口均非零退出并输出错误。缺端口仍能读取，端口为零。
- **判断**　配置解析成功能保证服务可用吗？
- **依据**　`mediahub/pkg/config/config.go:54-64`
- **检查**　`python study.py C2 --check` · [测试](../testdata/acceptance/pkg/config/C2_test.go)
- **Git 范围**　`testdata/acceptance/pkg/config/C2_test.go`
- **提交建议**　`test(config): 隔离启动失败与缺省值`
- **下一卡**　[L0](#l0)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　损坏 YAML 后 panic 也返回非零，够吗？

<details><summary>对照理由</summary>

- **核对**　不够。35 行还排除了 panic 和测试自身失败。

</details>
</details>

<a id="l0"></a>

## L0 认识 Logrus 调用链

04 · Logrus · 15 分钟 · AI 实测

- **场景**　同一个 Info 名字可以经包函数或独立实例调用。先找谁持有输出目标。
- **链路**　业务调用 → 项目包装器 → 携带字段的 Entry → 底层 Logger 的输出
- **先猜**　只给新实例设置缓冲区，直接调用包级 Info，缓冲区一定能看到消息吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　把接收者圈起来，确认谁拿到了 SetOutput。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　包级函数使用默认对象。只改独立实例时，包级消息不会因此转到它的缓冲区。
- **起手**　让 AI 用两个不同标记做隔离观察，只记录每条消息去了哪。
- **止步**　先不追格式化和调用栈。

- **第一步**　只看 ILogger 和实例字段，分清包级 Info 和对象 Info 的输出归属。无需另写代码。
- **速查**　Logrus v1.9.3。独立实验可用 l := logrus.New()，l.SetOutput(&buf)，l.WithField("job", "demo").Info("ready")。buf 是 bytes.Buffer。只找 ready 和 job，不匹配时间戳。
- **验收**　能区分 Logger、Entry 和项目包装器，解释派生字段的归属。保留一行调用链，暂不实现。
- **判断**　创建子 Entry 会不会创建新输出流？
- **依据**　`mediahub/pkg/log/log.go:11-38`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`docs/progress.md`
- **提交建议**　`docs(log): 记录日志所有权`
- **下一卡**　[L1](#l1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　用同一实例派生带 job 的 Entry，必须另配输出吗？

<details><summary>对照理由</summary>

- **核对**　不用。它仍关联这个底层 Logger。

</details>
</details>

<a id="l1"></a>

## L1 让一条日志可观察

04 · Logrus · 35 分钟 · AI 验收

- **场景**　开发时想看调试消息，部署时只保留错误。一个实例的配置不能污染另一个。
- **链路**　日志方法 → 当前实例的级别过滤 → 对应缓冲区
- **先猜**　先设 error，再设未知级别，随后输出 Info 和 Error，能看到哪条？

<details><summary>卡住时看一条提示</summary>

- **提示**　只看最后一次合法的设置。

</details>

<details><summary>猜完再看 · 测试原文第 15-21,25-33 行与本次动作</summary>

- **读行**　15-21,25-33
- **定位**　17/26,27,31,32
- **读法**　17 行设 error，空串与未知值应保留它。broken 应出现，filtered 不应出现。
- **起手**　先让一个实例的 Info 写入传入的缓冲区，再碰级别切换。
- **止步**　只比消息内容和去向，不对齐时间戳。

- **第一步**　实现 ILogger、NewLogger 和实例的输出、级别设置。先让 Info 能写到传入的 io.Writer。
- **速查**　logrus.NewEntry(l) 关联底层 Logger。logrus.ParseLevel 返回级别和错误。Entry.Log 与 Logf 分别处理普通参数与格式串。源码方法名是 InfoF。
- **验收**　默认隐藏 Debug，混合大小写可解析，空串和错误级别保持原值。两个新实例互不干扰。另核对包级输出。
- **判断**　哪些字段属于稳定输出，哪些不适合断言？
- **依据**　`mediahub/pkg/log/log.go:133-175`
- **依赖**　按需由学习者在模块根执行 `go get github.com/sirupsen/logrus@v1.9.3`，已满足时跳过，检查依赖差异。
- **检查**　`python study.py L1 --check` · [测试](../testdata/acceptance/pkg/log/L1_test.go)
- **Git 范围**　`pkg/log go.mod go.sum` · 示例 `pkg/log/log.go`
- **提交建议**　`feat(log): 实现实例输出和级别过滤`
- **下一卡**　[L2](#l2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　刚创建的第二个实例发 Info，会被第一个的 error 挡住吗？

<details><summary>对照理由</summary>

- **核对**　不会。新实例独立，separate 应在第二个输出里。

</details>
</details>

<a id="l2"></a>

## L2 派生字段的所有权

04 · Logrus · 25 分钟 · AI 验收

- **场景**　给一次请求加 trace 标记，既要避免污染其他请求，又要能统一调整输出。
- **链路**　父对象 → WithFields 派生子对象 → 父子记录写入缓冲区
- **先猜**　创建 child 后把传入 map 的 trace 从 alpha 换成 changed，child 再写会带哪个值？

<details><summary>卡住时看一条提示</summary>

- **提示**　区分调用时传进去的 map 和子记录自己留的字段。

</details>

<details><summary>猜完再看 · 测试原文第 14-18,21-23,30-35 行与本次动作</summary>

- **读行**　14-18,21-23,30-35
- **定位**　15/22
- **读法**　15 行修改输入。22 行仍找 alpha。30 行又从子对象改输出，父对象的错误能在新输出中找到。
- **起手**　纸上分别标出 trace 和写入目标的持有者，再实现派生。
- **止步**　顶层字段复制不能推断嵌套对象也深拷贝。

- **第一步**　实现 WithFields，分清新 Entry 保存的字段与共享 Logger 持有的输出。
- **速查**　Entry.WithFields(fields) 返回新 Entry 并浅复制顶层 map。嵌套指针仍共享。项目包函数 WithFields 返回 *Logger，方法返回 ILogger。
- **验收**　父记录无污染，子保留旧字段值，孙覆盖同名字段，底层级别和输出共享。
- **判断**　为何修改子 logger 的输出会影响父实例？
- **依据**　`mediahub/pkg/log/log.go:126-129`
- **检查**　`python study.py L2 --check` · [测试](../testdata/acceptance/pkg/log/L2_test.go)
- **Git 范围**　`pkg/log` · 示例 `pkg/log/log.go`
- **提交建议**　`feat(log): 保留派生字段与共享输出`
- **下一卡**　[L3](#l3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　子对象把级别调到 error 后，父对象发 Info 还会出现吗？

<details><summary>对照理由</summary>

- **核对**　不会。两者共用底层 Logger 的级别。

</details>
</details>

<a id="l3"></a>

## L3 定位正确的调用行

04 · Logrus · 35 分钟 · AI 验收

- **场景**　日志里的 caller 表示谁在哪一行调用。先把问题切小，暂时用固定的 sample.go:42 代替真实栈。
- **链路**　父对象 → 派生 child → 父开启位置开关 → child 和父各发一条 Info
- **先猜**　先派生，再只给父开启开关。两条 Info 中哪一条会带 sample.go？

<details><summary>卡住时看一条提示</summary>

- **提示**　L2 的输出是共享的。这里另画两格记录开关，标出创建 child 的时刻。

</details>

<details><summary>猜完再看 · 测试原文第 25-30,33-35 行与本次动作</summary>

- **读行**　25-30,33-35
- **定位**　29/30,34
- **读法**　25 行让定位函数固定返回同一位置。child 保留派生时的关闭状态，29 行输出不带文件名。33 行的父记录有位置。
- **起手**　只把派生与开启两行交换，纸上重走一次。再看 19–23 行，那里才需真实行号。
- **止步**　能解释开关后再数自己的调用层级。无需先通读 runtime，固定偏移不保证适合新增 helper。

- **第一步**　为日志添加 caller 信息，沿对象方法和包函数两条路径定位业务调用行。
- **速查**　runtime.Caller(0) 指当前调用点，skip 每增一层跳过一帧。runtime.FuncForPC(pc).Name() 取函数名。先数自己的路径，原版固定 4。
- **验收**　默认 Info 无 caller，Error 精确到测试调用行。开启后 Info 带 caller，已派生的开关不随父变。另记录 helper 偏移。
- **判断**　加一层 helper 后应如何判断日志位置是否符合预期？
- **依据**　`mediahub/pkg/log/log.go:66-83`
- **检查**　`python study.py L3 --check` · [测试](../testdata/acceptance/pkg/log/L3_test.go)
- **Git 范围**　`pkg/log` · 示例 `pkg/log/log.go`
- **提交建议**　`feat(log): 核对 caller 来源`
- **下一卡**　[L4](#l4)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　父先开启、再派生 child、最后父关闭。此时 child.Info 和父 Info 各会带位置吗？

<details><summary>对照理由</summary>

- **核对**　child 有，父没有。child 保留创建时的开关值。用这个顺序可以区分复制与共享。

</details>
</details>

<a id="l4"></a>

## L4 分辨 Hook、Fatal 和 Panic

04 · Logrus · 30 分钟 · AI 验收

- **场景**　业务日志平时写到 out。项目还接了一个 Hook，它能把选中的消息额外送到标准库日志。测试用第二个缓冲区 hook 接住那份转发。
- **链路**　业务调用 l → 正常日志输出 out ｜ 被选中时另发一份 → 标准库日志 → hook
- **先猜**　默认级别下先发 Info("quiet")，再发 Error("err-test")。哪条会出现在 hook 里？

<details><summary>卡住时看一条提示</summary>

- **提示**　两个 SetOutput 的接收者不同。native 代表 Go 标准库 log，l 代表你的项目实例。把两条消息各画一行。

</details>

<details><summary>猜完再看 · 测试原文第 15-21,23,33-35 行与本次动作</summary>

- **读行**　15-21,23,33-35
- **定位**　19/20,33,34
- **读法**　19 行发 quiet，20 行要求 hook 仍为空。23 行发 err-test，34 行在两份输出中都找它。这里只断言 quiet 没进 hook，未检查它是否写到 out。
- **起手**　先看 pkg/log 的 ILogger 和 NewLogger 返回类型，确认测试里的 l 能调用哪些方法。能编译后，只跟一条 Error 到两个输出。
- **止步**　先分清去向，再查 24–31 行的控制流。暂不读整个 Logrus。Hook 是转发动作，hook 变量只是接收结果的缓冲区。

- **第一步**　实现 Hook 的级别选择与转发，保留包装器对 Fatal 和 Panic 的原始控制流。
- **速查**　Hook 的 Levels 决定参与级别，Fire 接收 Entry。Entry.Log(FatalLevel, ...) 与调用 Fatal 方法有不同的控制流。用 defer 在同一 goroutine 捕获 panic。
- **验收**　Error 及更高严重级别两处都有记录。包装器 Fatal 返回。Panic 写出后触发 *logrus.Entry，测试恢复标准库输出。
- **判断**　为什么 C2 和 L4 都叫 Fatal 却不能用同一套断言？
- **依据**　`mediahub/pkg/log/hook.go:6-19`
- **检查**　`python study.py L4 --check` · [测试](../testdata/acceptance/pkg/log/L4_test.go)
- **Git 范围**　`pkg/log` · 示例 `pkg/log/hook.go pkg/log/log.go`
- **提交建议**　`feat(log): 验证钩子输出与控制流`
- **下一卡**　[L5](#l5)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　如果 Hook 把 Error 只转发给标准库，却吞掉正常输出，测试哪一处会抓到？

<details><summary>对照理由</summary>

- **核对**　第 34 行有两个缺失条件，out 缺 err-test 也会失败。两处都要有，不能只看 hook。

</details>
</details>

<a id="l5"></a>

## L5 轮转与缓存

04 · Logrus · 30 分钟 · AI 验收

- **场景**　多个调用者可能向同一路径写日志。没有消息时不希望先创建一堆空文件。
- **链路**　路径 → 取 writer → 首次 Write → 文件和备份
- **先猜**　同一路径取两次 writer，一次也没写。对象是否相同，文件是否存在？

<details><summary>卡住时看一条提示</summary>

- **提示**　把拿到写入工具和执行写入分开。

</details>

<details><summary>猜完再看 · 测试原文第 11-12,16-22,25,28-29 行与本次动作</summary>

- **读行**　11-12,16-22,25,28-29
- **定位**　12/16,19
- **读法**　16 行比较对象，19 行检查文件。串行同路径复用，首次写入前文件不存在。
- **起手**　只验证同一路径重复获取和首次写入的分界。
- **止步**　串行缓存无法证明并发首用只构造一次。

- **第一步**　实现按路径获取轮转 writer 的入口，保留按需创建和缓存。
- **速查**　lumberjack.v2 v2.2.1 提供 io.Writer。写入一条超过限制的消息可能直接报错。RWMutex 保护单次读写，分开的查找和创建仍可能重复。
- **验收**　串行缓存按路径复用，首次写入才建文件。空路径 panic。检查备份及原配置 1 MiB、15 份、7 天、本地时间。
- **判断**　race 检查通过能证明只创建了一个 writer 吗？
- **依据**　`mediahub/pkg/log/rotate_writer.go:38-58`
- **依赖**　按需由学习者在模块根执行 `go get gopkg.in/natefinch/lumberjack.v2@v2.2.1`，已满足时跳过，检查依赖差异。
- **检查**　`python study.py L5 --check` · [测试](../testdata/acceptance/pkg/log/L5_test.go)
- **Git 范围**　`pkg/log go.mod go.sum` · 示例 `pkg/log/rotate_writer.go`
- **提交建议**　`feat(log): 按路径复用轮转输出`
- **下一卡**　[L6](#l6)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　换一个路径，两个 writer 还能是同一个对象吗？

<details><summary>对照理由</summary>

- **核对**　不能。16 行也比较了带 .other 的另一路径。

</details>
</details>

<a id="l6"></a>

## L6 区分并发读取和并发配置

04 · Logrus · 20 分钟 · AI 验收

- **场景**　线上很多请求同时记日志，观察固定配置下是否漏写。
- **链路**　一次 SetOutput → 32 个并发 Info → 等待结束 → 统计标记
- **先猜**　数到 32 条消息，可以据此允许运行中并发修改配置吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　标出所有写配置的语句，看看它们在 goroutine 启动前还是里面。

</details>

<details><summary>猜完再看 · 测试原文第 12-19 行与本次动作</summary>

- **读行**　12-19
- **定位**　16/19
- **读法**　12 行只配置一次。18 行等所有写完再计数，整个实验没有并发修改配置。
- **起手**　先说出 32 在数什么，再由 AI 在环境允许时加 race 检查。
- **止步**　不要从一次计数推出所有场景都无竞态。

- **第一步**　随 L5 交给 AI 做并发回归。区分启动后并发写日志和运行中修改配置。
- **速查**　并发写入正确不能证明配置读写也安全。race 仅检测实际执行到的数据竞争。
- **验收**　配置固定后并发写入 32 条，数量准确。AI 单独说明竞态检测的运行条件与覆盖边界。
- **判断**　日志是否允许运行时改级别？要付出什么同步成本？
- **依据**　`mediahub/pkg/log/log.go:32-76`
- **检查**　`python study.py L6 --check` · [测试](../testdata/acceptance/pkg/log/L6_test.go)
- **Git 范围**　`testdata/acceptance/pkg/log/L6_test.go`
- **提交建议**　`test(log): 记录启动配置后的并发行为`
- **下一卡**　[E1](#e1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　去掉 Wait，数到 29 就能证明日志丢失吗？

<details><summary>对照理由</summary>

- **核对**　不能。读取时可能仍有任务未完成，还可能引入并发读写问题。

</details>
</details>

<a id="e1"></a>

## E1 错误文本与 JSON

05 · 错误与身份 · 20 分钟 · AI 验收

- **场景**　上传失败时开发者要看原因，客户端却可能只收到一个空对象。
- **链路**　错误对象 → Error 文本给日志 ｜ JSON 编码给客户端
- **先猜**　只用 NewByMsg("bad image")，日志文字和 HTTP JSON 会完全相同吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　一个走 Error 方法，另一个看 JSON 可见字段。

</details>

<details><summary>猜完再看 · 测试原文第 13-18 行与本次动作</summary>

- **读行**　13-18
- **定位**　17/13,18
- **读法**　17 行把同一个对象交给编码器。18 行分别核对文本 bad image 和 JSON {}。
- **起手**　从一条普通消息开始，先写清两个观察者分别读什么。
- **止步**　先不设计新错误协议。

- **第一步**　实现错误对象的构造、Error 方法与公开字段，保留无错误码时的行为。
- **速查**　encoding/json 只导出公开字段，omitempty 跳过零值。error 接口只要求 Error() string。检查 err 是否为 nil 和检查文本是两件事。
- **验收**　普通消息能读到文本但序列化为 {}。显式码有 err_code、err_msg。未知码有错误对象且文本可为空。
- **判断**　日志里有消息为何 HTTP 仍可能是空对象？
- **依据**　`mediahub/pkg/zerror/zerror.go:8-34`
- **检查**　`python study.py E1 --check` · [测试](../testdata/acceptance/pkg/zerror/E1_test.go)
- **Git 范围**　`pkg/zerror` · 示例 `pkg/zerror/zerror.go pkg/zerror/error_code.go`
- **提交建议**　`feat(zerror): 区分日志消息和公开字段`
- **下一卡**　[E2](#e2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　未知错误码没有文本，就能当作 nil 吗？

<details><summary>对照理由</summary>

- **核对**　不能。仍有错误对象，JSON 还会保留 err_code。

</details>
</details>

<a id="e2"></a>

## E2 聚合与切片别名

05 · 错误与身份 · 25 分钟 · AI 验收

- **场景**　批量操作收集了 A、B、C 三个错误，外部调用者打算修改展开结果。
- **链路**　聚合对象 e → 函数 Errors(e) 或方法 e.Errors() → 调用者改第一项
- **先猜**　修改 Errors(e)[0] 之后，原对象第一项会变吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　留意函数和方法的括号分别跟在哪。

</details>

<details><summary>猜完再看 · 测试原文第 13-15,18-24 行与本次动作</summary>

- **读行**　13-15,18-24
- **定位**　18/19
- **读法**　18 行改函数返回值，19 行仍应读到 a。22 行改方法返回值，原文本变为 B、B、C。
- **起手**　只画两个切片各指向哪块存储，先不处理嵌套。
- **止步**　替换某个槽位只能验证切片别名，无法证明元素深拷贝。

- **第一步**　实现错误聚合和展开，区分 Errors 函数与同名方法对底层切片的处理。
- **速查**　切片赋值复制描述符。复制元素才得到独立的底层数组。类型断言可以区分普通 error 与 *ZError。
- **验收**　顺序 A;B;C。函数返回副本，方法暴露内部切片。只聚合带码无内部错误的对象会丢失文本。
- **判断**　为什么全 nil 和带码错误可能有相同的聚合结果？
- **依据**　`mediahub/pkg/zerror/zerror.go:36-100`
- **检查**　`python study.py E2 --check` · [测试](../testdata/acceptance/pkg/zerror/E2_test.go)
- **Git 范围**　`pkg/zerror` · 示例 `pkg/zerror/zerror.go`
- **提交建议**　`feat(zerror): 核对错误集合的复制语义`
- **下一卡**　[A1](#a1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　只改 e.Errors()[0]，再从 Errors(e) 读第一项会怎样？

<details><summary>对照理由</summary>

- **核对**　能读到修改后的值。后一次复制取自已经被改的内部切片。

</details>
</details>

<a id="a1"></a>

## A1 用本地用户中心验证身份

05 · 错误与身份 · 30 分钟 · AI 验收

- **场景**　用户带令牌访问上传接口，应用先问本地模拟的用户中心该用户是谁。
- **链路**　Authorization → Auth → 本地用户中心响应 → 下游或错误
- **先猜**　用户中心返回状态 200，但内容只有一个感叹号。能进入业务处理器吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　HTTP 送达和解出身份是两个条件。

</details>

<details><summary>猜完再看 · 测试原文第 20-21,39-41,45-50 行与本次动作</summary>

- **读行**　20-21,39-41,45-50
- **定位**　48/21,49
- **读法**　21 行把坏 JSON 对应到 500。49 行还检查 called，失败时业务处理器没有执行。
- **起手**　先把成功、拒绝、解析失败写成三行，只实现其中一条路径。
- **止步**　用虚构身份和本地端点。连接故障需要另测。

- **第一步**　实现 middleware.Auth()。区分匿名、身份校验成功、上游拒绝和服务故障，地址从配置读取。
- **速查**　json.Unmarshal 需要指针。c.Set 和 GetInt64 的类型须一致。AI 提供本地用户中心和虚构身份。
- **验收**　GET 到约定路径，成功写入 ID、名称和头像。401 保持 401，500 和坏 JSON 返回 500，下游未执行。另查网络错误。
- **判断**　用户被拒绝和校验服务不可用怎样区别？
- **依据**　`mediahub/middleware/auth.go:15-77`
- **检查**　`python study.py A1 --check` · [测试](../testdata/acceptance/middleware/A1_test.go)
- **Git 范围**　`middleware pkg/config` · 示例 `middleware/auth.go`
- **提交建议**　`feat(auth): 对照本地用户中心契约`
- **下一卡**　[A2](#a2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　上游明确返回 401，与坏 JSON 返回同一状态吗？

<details><summary>对照理由</summary>

- **核对**　拒绝保留 401，坏 JSON 归入 500。两种都不进入下游。

</details>
</details>

<a id="a2"></a>

## A2 全局身份回归

05 · 错误与身份 · 20 分钟 · AI 验收

- **场景**　把身份校验挂回整机时，预检和匿名访问有不同的调用成本。
- **链路**　Setup → Cors → Auth → 业务路由 ｜ 本地身份调用计数
- **先猜**　OPTIONS /health 带无效身份，用户中心收到几次请求？

<details><summary>卡住时看一条提示</summary>

- **提示**　沿 G2.2 找哪一层有权提前结束。

</details>

<details><summary>猜完再看 · 测试原文第 35,40-53 行与本次动作</summary>

- **读行**　35,40-53
- **定位**　49/43,44,50,51,52
- **读法**　43 行预检是 204、0 次。50 行同时查状态和计数，因此能看出是否错误触发了身份校验。
- **起手**　在 Setup 标出两个中间件注册顺序，先走一遍预检。
- **止步**　不需在每个业务函数重复鉴权。

- **第一步**　回到 Setup，全局装配 CORS 和 Auth，保留预检短路与匿名访问。
- **速查**　Engine.Use 影响之后装配的路由。注意注册顺序以及未匹配请求经过的中间件。
- **验收**　匿名和预检零调用，有效身份一次，拒绝和故障一次且空体。核对探活、静态、首页和预检都在正确范围。
- **判断**　为什么不读取用户数据的探活仍可能返回 401？
- **依据**　`mediahub/main.go:40-51`
- **检查**　`python study.py A2 --check` · [测试](../testdata/acceptance/pkg/router/A2_test.go)
- **Git 范围**　`pkg/router middleware cmd` · 示例 `pkg/router/router.go`
- **提交建议**　`feat(auth): 验证全局装配顺序`
- **下一卡**　[U2](#u2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　换成 GET /missing 并带无效令牌，先看见 404 还是 401？

<details><summary>对照理由</summary>

- **核对**　401。全局校验先拒绝请求，调用一次用户中心。

</details>
</details>

<a id="u2"></a>

## U2 连接上传与短链替身

06 · 上传和 COS · 35 分钟 · AI 验收

- **场景**　存储已返回长地址，客户端要的是短地址。现在补上 G4.2 暂时没走的分支。
- **链路**　成功上传 → 长地址、身份和公开标记 → 短链函数 → 客户端 JSON
- **先猜**　短链调用返回空串且 error 为 nil，原项目会返回 500 吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　区分返回的字符串和独立的错误值。

</details>

<details><summary>猜完再看 · 测试原文第 62-63,67-70,72-77,102,105,109 行与本次动作</summary>

- **读行**　62-63,67-70,72-77,102,105,109
- **定位**　102/63,105,109
- **读法**　75 行模拟空结果且无错。63 行对应 200。109 行要求仍有 url 字段，值为空串。
- **起手**　先把存储得到的长地址送入替身，核对参数后再写返回。
- **止步**　不用启动 gRPC。空值按原行为记录，另列改进。

- **第一步**　接上 G4.2 的成功分支，把对象地址、用户 ID 和公开标记交给短链调用。
- **速查**　函数值可以表示可替换的出站调用。此阶段无需连接 RPC。公开标记只代表发送给短链的字段。
- **验收**　先存储后短链。短链收到存储 URL、ID 和公开标记。成功只返回 url，失败 500 和 {}，空短链保留 200。
- **判断**　如何避免把对象地址当成最终返回值？
- **依据**　`mediahub/controller/file.go:63-98`
- **检查**　`python study.py U2 --check` · [测试](../testdata/acceptance/controller/U2_test.go)
- **Git 范围**　`controller` · 示例 `controller/file.go`
- **提交建议**　`feat(upload): 编排短链和失败返回`
- **下一卡**　[U3](#u3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　换成非空 error，上传已经完成，短链次数和状态怎样变？

<details><summary>对照理由</summary>

- **核对**　短链仍尝试一次，HTTP 变为 500，正文为 {}。

</details>
</details>

<a id="u3"></a>

## U3 在本机核对 COS PUT

06 · 上传和 COS · 35 分钟 · AI 验收

- **场景**　上传请求发往存储桶，用户读图片时可能从 CDN 取。两个地址服务不同的人。
- **链路**　对象名和字节 → SDK 的本地 PUT → 返回给调用者的访问地址
- **先猜**　配置 CDN 后，PUT 的接收端是否也改成 CDN？

<details><summary>卡住时看一条提示</summary>

- **提示**　把接收字节的服务器与返回字符串的前缀分别圈出来。

</details>

<details><summary>猜完再看 · 测试原文第 21-25,28,35-41 行与本次动作</summary>

- **读行**　21-25,28,35-41
- **定位**　36/21,35,41
- **读法**　35 行同时传入本地服务器和 CDN。服务器仍收到 PUT，返回地址优先拼 CDN。
- **起手**　先只标出目标主机和访问地址，再比对象名与实际 HTTP 路径。
- **止步**　双斜杠依赖 SDK 版本。此处不连真实云端。

- **第一步**　实现 COS 的上传方法和访问 URL 拼接，区分 bucket 和 CDN。AI 提供本地 HTTP 服务。
- **速查**　Content-MD5 取原始摘要的标准 Base64。SDK 还会检查服务端返回的 CRC64。
- **验收**　校验 PUT、字节、类型、MD5、CRC64 以及返回 URL。v0.7.55 对 /public/test.png 实测请求路径 //public/test.png。另测 nil 摘要。
- **判断**　对象名、HTTP 路径、访问 URL 为什么可能不同？
- **依据**　`mediahub/pkg/storage/cos/cos.go:47-76`
- **依赖**　按需由学习者在模块根执行 `go get github.com/tencentyun/cos-go-sdk-v5@v0.7.55`，已满足时跳过，检查依赖差异。
- **检查**　`python study.py U3 --check` · [测试](../testdata/acceptance/pkg/storage/cos/U3_test.go)
- **Git 范围**　`pkg/storage/cos go.mod go.sum` · 示例 `pkg/storage/cos/cos.go`
- **提交建议**　`feat(cos): 核对上传摘要与地址`
- **下一卡**　[U4](#u4)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　CDN 留空，返回地址该用哪个前缀？

<details><summary>对照理由</summary>

- **核对**　回退到 bucket 端点，本例就是本地服务器地址。

</details>
</details>

<a id="u4"></a>

## U4 串接本地存储和短链替身

06 · 上传和 COS · 25 分钟 · AI 验收

- **场景**　用真实的存储适配器连接模拟桶，复查存储失败是否会触发下游。
- **链路**　本地 POST → COS 适配器 → 本地 PUT → 短链替身
- **先猜**　模拟桶明确拒绝了 PUT 并回 403，短链会被叫几次？

<details><summary>卡住时看一条提示</summary>

- **提示**　先问是否拿到了可交给短链的地址。

</details>

<details><summary>猜完再看 · 测试原文第 23,29,35,40-42,64-67 行与本次动作</summary>

- **读行**　23,29,35,40-42,64-67
- **定位**　64/65,66
- **读法**　29 行证明本机收到过 PUT。65 行要求 403 分支回 500 和 {}，短链为 0。
- **起手**　分别圈出 puts 和 calls 的增量位置，只比成功和拒绝两组。
- **止步**　拒绝分支只要求发生过 PUT，不能推断严格只尝试一次。

- **第一步**　随 U3 交给 AI 验收真实存储适配器与本地短链替身的组合。无需另写代码。
- **速查**　SDK 可能重试，区分一次业务调用与多次网络请求。
- **验收**　PUT 成功才调用短链，收到的是 CDN 地址。存储返回 403 时 HTTP 500、短链零次。
- **判断**　如何确认第三方请求真发出过？
- **依据**　`mediahub/controller/file.go:70-90`
- **检查**　`python study.py U4 --check` · [测试](../testdata/acceptance/controller/U4_test.go)
- **Git 范围**　`testdata/acceptance/controller/U4_test.go`
- **提交建议**　`test(upload): 验证本地存储调用顺序`
- **下一卡**　[U5](#u5)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　成功分支短链收到 bucket 地址而非配置的 CDN，哪里能看出来？

<details><summary>对照理由</summary>

- **核对**　42 行检查前缀，错误地址会导致替身返回错误，成功响应也随之不符。

</details>
</details>

<a id="u5"></a>

## U5 记录上传边界

06 · 上传和 COS · 15 分钟 · AI 实测

- **场景**　上传看似正常，但界面提示、服务端检查和云端权限可能各管一段。
- **链路**　页面选择 → HTTP 读取 → 解码和命名 → 存储权限 → 短链
- **先猜**　页面限制了文件大小，能否据此保证服务端不会读入更大文件？

<details><summary>卡住时看一条提示</summary>

- **提示**　想一个完全不经过页面的 HTTP 请求。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　直接请求可绕开页面限制。需要另查服务端限流、读取上限与代理策略。
- **起手**　只找出服务端第一次读取请求体的位置，标明已证实和未知的限制。
- **止步**　只留一个二开问题，本轮先不改行为。

- **第一步**　区分读取、解码、命名、存储和 RPC 的资源边界。选一个问题留到二开。
- **速查**　io.ReadAll 保留完整内容。DecodeConfig 可读尺寸。MaxBytesReader 属于后续设计候选。Context 取消需要显式传递。
- **验收**　能区分前端提示、实际限制、内容格式、原扩展名、ACL 和超时。保留原行为，将改进单列。
- **判断**　哪些结论依赖部署方提供的策略？
- **依据**　`mediahub/controller/file.go:43-89`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`docs/progress.md`
- **提交建议**　`docs(upload): 记录上传边界`
- **下一卡**　[R1](#r1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　看到文件名在 public 目录下，可以断定匿名可读吗？

<details><summary>对照理由</summary>

- **核对**　不能。对象路径没有证明桶策略或实际 ACL，需要部署侧证据。

</details>
</details>

<a id="r1"></a>

## R1 读懂连接生命周期

07 · gRPC · 15 分钟 · AI 实测

- **场景**　短链客户端需要一个可用通道来发请求，归还时还要处理已经失效的对象。
- **链路**　NewPool → Get 借通道 → 发 RPC → Put 归还
- **先猜**　第一次拿到 Shutdown 的连接，应该马上拿它发 RPC 吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　先只追状态检查失败后的那一条边。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　原包 Get 第 35–36 行只重取一次，直接覆盖原引用，没有主动调用 Close。Put 第 41–43 行才显式关闭坏连接。重取也未保证健康。
- **起手**　在纸上给 Get 和 Put 各标出检查状态后执行的动作，圈出唯一的 Close。
- **止步**　原实现没有给出容量承诺，不先设计通用池。

- **第一步**　画 NewPool、Get、RPC、Put。给每个分支标出能否复用、何时关闭。
- **速查**　sync.Pool.New 在缺对象时才调用。缓存项随时可消失，不能用相同指针作为验收依据。
- **验收**　能解释延迟拨号，Shutdown 和 TransientFailure 下 Get 只重取一次，Put 关闭。未提供容量或统一关闭。
- **判断**　如果首次取到坏连接，谁关闭它？
- **依据**　`mediahub/pkg/grpc-client-pool/grpc_client_pool.go:18-46`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`docs/progress.md`
- **提交建议**　`docs(grpc): 记录连接状态表`
- **下一卡**　[R2](#r2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　Put 时发现 TransientFailure，仍要放回池吗？

<details><summary>对照理由</summary>

- **核对**　按本项目规则关闭并舍弃。这里只复现项目取舍。

</details>
</details>

<a id="r2"></a>

## R2 单通道并发实验

07 · gRPC · 25 分钟 · AI 隔离实验

- **场景**　准备写池之前，先观察一个 gRPC ClientConn 能否让多次调用共用。
- **链路**　同一个 conn → 并发健康检查 → 内存服务端计数
- **先猜**　同时发 12 个请求，必须先准备 12 个 ClientConn 吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　在循环内找谁是新建的，谁来自循环外。

</details>

<details><summary>猜完再看 · 测试原文第 40-47,52-54 行与本次动作</summary>

- **读行**　40-47,52-54
- **定位**　46/47,53
- **读法**　46 行反复使用同一个 conn 创建客户端。等待后服务端收到 12 次调用，实验并不需要 12 个 ClientConn。
- **起手**　只标出 conn 与 12 的位置，让 AI 跑内存实验。
- **止步**　内存实验没有测真实 TCP 数量或吞吐量。

- **第一步**　看单个 ClientConn 的并发能力。AI 负责内存通道实验，学习者无需写池或服务端。
- **速查**　grpc v1.62.1。bufconn.Listen 提供内存监听器，WithContextDialer 接入。context.WithTimeout 给实验设置上限。先关闭 client 再停止 server。
- **验收**　同一个 ClientConn 承载 12 次请求，服务端计数 12。解释为何不能由此推算 TCP 数量。
- **判断**　何时值得额外封装一个连接池？
- **依据**　`mediahub/pkg/grpc-client-pool/grpc_client_pool.go:10-18`
- **依赖**　按需由学习者在模块根执行 `go get google.golang.org/grpc@v1.62.1`，已满足时跳过，检查依赖差异。
- **检查**　`python study.py R2 --check` · [测试](../testdata/acceptance/pkg/grpc-client-pool/R2_test.go)
- **Git 范围**　`go.mod go.sum`
- **提交建议**　`build(grpc): 引入短链客户端依赖`
- **下一卡**　[R3](#r3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　把计数改到 100 就能判断是否需要池吗？

<details><summary>对照理由</summary>

- **核对**　不能。还需真实负载下的延迟、并发限制和资源数据。

</details>
</details>

<a id="r3"></a>

## R3 借出归还与坏连接

07 · gRPC · 30 分钟 · AI 验收

- **场景**　启动时创建池，真正需要通道的时刻可能晚很多。
- **链路**　NewPool → Get → 本地健康 RPC → Put
- **先猜**　只执行 NewPool，还没 Get，自定义拨号器应该被调用几次？

<details><summary>卡住时看一条提示</summary>

- **提示**　找 calls.Add(1) 位于普通函数体还是回调中。

</details>

<details><summary>猜完再看 · 测试原文第 24-25,29,35-37,43-46 行与本次动作</summary>

- **读行**　24-25,29,35-37,43-46
- **定位**　24/25
- **读法**　第 25 行要求初始化时为 0，45 行要求两轮结束后有过拨号。
- **起手**　先只实现池的创建与延迟创建连接，再接借还。
- **止步**　实验没有覆盖所有瞬态，也不要求两次借到相同指针。

- **第一步**　按 R1 的状态规则实现 NewPool、Get 和 Put。明确坏连接何时关闭与重取。
- **速查**　grpc.Dial 默认异步，返回 conn 不证明通道就绪。GetState 是瞬时快照。Idle 允许再次建立底层连接。
- **验收**　可借用并完成本地 RPC，归还关闭连接不阻塞。另记录 nil 和瞬时失败分支的未覆盖条件。
- **判断**　为何不能预期任意错误地址都立即返回 dial error？
- **依据**　`mediahub/pkg/grpc-client-pool/grpc_client_pool.go:18-46`
- **检查**　`python study.py R3 --check` · [测试](../testdata/acceptance/pkg/grpc-client-pool/R3_test.go)
- **Git 范围**　`pkg/grpc-client-pool go.mod go.sum` · 示例 `pkg/grpc-client-pool/grpc_client_pool.go`
- **提交建议**　`feat(grpc): 复刻借还状态处理`
- **下一卡**　[R4](#r4)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　第二轮先 Close 再 Put，能由此证明池内没有留下任何坏对象吗？

<details><summary>对照理由</summary>

- **核对**　不能。此处没有再借出核对内部内容。还要检查 Put 的状态分支。

</details>
</details>

<a id="r4"></a>

## R4 生成 proto 与检查 metadata

07 · gRPC · 35 分钟 · AI 验收

- **场景**　短链服务要知道图片地址、用户和权限，还要知道谁调用了它。
- **链路**　客户端请求消息与上下文 → GetShortUrl → 服务端读字段和 metadata
- **先猜**　消息的 UserID 已经是 7，省掉上下文中的演示令牌会通过吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　用户字段和调用凭证来自两处。

</details>

<details><summary>猜完再看 · 测试原文第 21-26,43-45 行与本次动作</summary>

- **读行**　21-26,43-45
- **定位**　43/25
- **读法**　43 行同时传上下文和消息。25 行另外检查 authorization，省掉令牌会失败。
- **起手**　先把 proto 消息里的字段和上下文里的值分到两列，再生成接口。
- **止步**　先不实现远端服务。这里检查演示值和方法名。

- **第一步**　对照 shorturl.proto 的包、方法与字段编号。按 docs/interfaces.md 生成代码，接上客户端调用和 metadata。
- **速查**　proto 规定线协议。protoc-gen-go 生成消息，protoc-gen-go-grpc 生成调用接口。metadata.NewOutgoingContext 设置出站值，接收端按小写键读取。
- **验收**　本地服务收到完整方法名、url、userID、isPublic 与演示 metadata。另记录 RPC 失败、超时和空值。
- **判断**　为什么 GetOriginalUrl 不能出现在 HTTP 路由表？
- **依据**　`mediahub/services/shorturl/proto/shorturl.proto:1-19`
- **检查**　`python study.py R4 --check` · [测试](../testdata/acceptance/services/R4_test.go)
- **Git 范围**　`services go.mod go.sum` · 示例 `services/services.go services/shorturl/proto/shorturl.proto services/shorturl/proto/shorturl.pb.go services/shorturl/proto/shorturl_grpc.pb.go`
- **提交建议**　`feat(shorturl): 对齐短链协议与元数据`
- **下一卡**　[R5](#r5)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　字段正确但 RPC 方法名拼错，能靠消息类型相同补救吗？

<details><summary>对照理由</summary>

- **核对**　不能。服务按完整方法分派，请求可能根本到不了这个方法。

</details>
</details>

<a id="r5"></a>

## R5 首次初始化与生命周期

07 · gRPC · 25 分钟 · AI 验收

- **场景**　服务启动后配置可能被改写。要确定后续请求拿到的池是否重新构造。
- **链路**　配置地址 → 第一次取池 → 改地址 → 再取池
- **先猜**　改了地址后第二次取池，应该看到新的指针吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　区分触发初始化的时刻和读取已有对象的时刻。

</details>

<details><summary>猜完再看 · 测试原文第 16-23 行与本次动作</summary>

- **读行**　16-23
- **定位**　17/22
- **读法**　17 行保存 first，21 行改配置，22 行要求再次取得同一个池。
- **起手**　只找到首次读取配置和保存池的位置。
- **止步**　指针比较没有拨号，不能证明并发首用安全或流量流向。

- **第一步**　在短链客户端实现首次取池与复用，区分初始化时的地址与后续配置。
- **速查**　sync.Once 保证经过 Do 的初始化只执行一次。无同步地提前读取共享变量仍需单独判断。此卡不实际连远端。
- **验收**　先后两次取到同一个池。记录单例初始化和连接关闭责任。并发首用需另做受控实验。
- **判断**　改配置是否会让现有池自动重建？
- **依据**　`mediahub/services/shorturl/client.go:12-28`
- **检查**　`python study.py R5 --check` · [测试](../testdata/acceptance/services/shorturl/R5_test.go)
- **Git 范围**　`services/shorturl` · 示例 `services/shorturl/client.go`
- **提交建议**　`feat(shorturl): 验证客户端初始化`
- **下一卡**　[R6](#r6)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　同一个池指针能证明两次请求走同一条 TCP 连接吗？

<details><summary>对照理由</summary>

- **核对**　不能。池、逻辑通道和底层连接是不同对象。

</details>
</details>

<a id="r6"></a>

## R6 完成离线上传链

07 · gRPC · 40 分钟 · AI 验收

- **场景**　把已验证的上传、存储、短链拼回实际启动入口，找出测试接线和应用接线之间的差距。
- **链路**　客户端 → 启动路由 → Controller.Upload → 本地桶 → 本地 gRPC → JSON
- **先猜**　测试里 POST / 成功，能证明 main 启动后的 /api/v1/file/upload 一定可用吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　找引擎由谁创建、路由由谁注册，比较测试与 main 两条路径。

</details>

<details><summary>猜完再看 · 测试原文第 93-95,99-100,105,118-124 行与本次动作</summary>

- **读行**　93-95,99-100,105,118-124
- **定位**　121/99,100,105,118
- **读法**　99 行测试自己建引擎，挂的是临时根路径。真实路由是否拿到非空依赖，需要另验。
- **起手**　从 cmd 沿 Setup 追到上传构造，先核对传入的存储和短链对象。
- **止步**　用虚构配置和本地端点实发规范路径。不要连接云端，没实发就保留未验证。

- **第一步**　把 COS、短链客户端和上传 Controller 接到实际启动路径。AI 使用本地 HTTP 与 gRPC 端点回归。
- **速查**　原调用使用 Background，没有继承入站 deadline。区分拨号、发起 RPC 与收到响应。
- **验收**　匿名与登录路径、标记、metadata、调用次数均正确。RPC 失败 500，空 URL 200。实际入口使用同一依赖。
- **判断**　谁应该负责取消请求和关闭长连接？
- **依据**　`mediahub/controller/file.go:70-98`
- **检查**　`python study.py R6 --check` · [测试](../testdata/acceptance/controller/R6_test.go)
- **Git 范围**　`cmd controller pkg/router services` · 示例 `cmd/main.go controller/file.go pkg/router/router.go`
- **提交建议**　`feat(upload): 接通 COS 上传与短链客户端`
- **下一卡**　[F1](#f1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　四次请求的 PUT 与 RPC 总数都是 4，能保证每次都只调用一次吗？

<details><summary>对照理由</summary>

- **核对**　不能。总数会掩盖一次多调、一次漏调，需要按请求分组观察。

</details>
</details>

<a id="f1"></a>

## F1 核对浏览器请求

08 · 浏览器 · 25 分钟 · AI 实测

- **场景**　开发和生产共用首页请求，API 前缀可能被不同配置重复拼接。
- **链路**　页面 → 请求库基址加相对路径 → 浏览器网络面板
- **先猜**　基址已经包含 /api，调用方再写 /api/v1/home，最终路径符合后端吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　先把基址、相对路径分别写下，只拼一次。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　按本项目的 axios 组合会多出一段 /api。网络面板应看到 GET /api/v1/home。
- **起手**　只观察一条本地首页请求的方法和最终路径，再对照上传。
- **止步**　看不到请求就先检查是否触发。不要记录真实令牌。

- **第一步**　在 mediahub-web 中配置前端请求入口，区分开发和生产的 API 基址。
- **速查**　axios.create 的 baseURL 拼相对路径。Vite 读取 import.meta.env.VITE_API_BASE_URL。开发用 http://localhost:8080/api，生产 /api。修改环境变量后重启开发服务。
- **验收**　开发和生产的最终路径均为 /api/v1/home 与 /api/v1/file/upload。区分匿名和虚构登录身份。保存方法和路径即可。
- **判断**　哪个组件负责增加 /api，哪个负责增加 /v1？
- **依据**　`mediahub-web/src/api/api.ts:1-14`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`mediahub-web/src/api mediahub-web/src/request mediahub-web/package.json mediahub-web/package-lock.json` · 示例 `mediahub-web/src/api/api.ts`
- **提交建议**　`feat(web): 对齐前端请求入口`
- **下一卡**　[F2](#f2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　首页能 GET，上传也能用 GET 吗？

<details><summary>对照理由</summary>

- **核对**　上传用 POST /api/v1/file/upload。路径和方法需要一起核对。

</details>
</details>

<a id="f2"></a>

## F2 跟踪成功与失败响应

08 · 浏览器 · 25 分钟 · AI 实测

- **场景**　上传失败后页面要告诉用户发生了什么，断网时可能连状态码都没有。
- **链路**　请求结果 → 响应拦截器 → 页面成功或失败回调
- **先猜**　断网时直接读 error.response.status，最先可能出什么错？

<details><summary>卡住时看一条提示</summary>

- **提示**　画一条服务器有回复的路径，再画一条根本没有回复的路径。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　response 可能缺失，直接访问会再抛异常并遮住原故障。观察失败回调实际收到什么。
- **起手**　只用本地模拟服务对比一次 HTTP 500 和一次断网。
- **止步**　先保证错误能到页面，不先统一所有文案。

- **第一步**　实现响应拦截器，统一成功结果和错误反馈。注意网络中断时可能没有响应。
- **速查**　响应拦截器先运行，随后才到 then(success, failure)。Promise.reject 保持失败，finally 适合释放加载状态。
- **验收**　成功包装 data 和 status。失败走 status 和 message，网络中断的 status 可缺失。核对 413、500、504 和断网提示。
- **判断**　服务端返回 {} 时错误文案来自哪里？
- **依据**　`mediahub-web/src/request/request.ts:22-49`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`mediahub-web/src/request` · 示例 `mediahub-web/src/request/request.ts`
- **提交建议**　`feat(web): 验证请求包装和失败反馈`
- **下一卡**　[F3](#f3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　拦截器把失败对象当普通值 return，后续哪个回调可能收到它？

<details><summary>对照理由</summary>

- **核对**　Promise 可能转为成功，成功回调收到失败对象。要检查错误是否继续被拒绝。

</details>
</details>

<a id="f3"></a>

## F3 联调展示、上传与复制

08 · 浏览器 · 35 分钟 · AI 实测

- **场景**　用户上传后需要看到短链并能再操作。失败时按钮必须能恢复。
- **链路**　选择文件 → FormData → 请求 → 页面更新 loading 与结果
- **先猜**　服务器返回 500，只有成功回调会关闭 loading。用户下一次还能正常操作吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　沿失败返回路径找最后一次设置 loading 的位置。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　失败时可能一直显示加载。通过模拟错误实际观察按钮是否恢复。
- **起手**　只走一次失败上传，定位加载开始和结束的两处代码。
- **止步**　上传成功和复制成功要分开验证。只用合成图片。

- **第一步**　接入首页展示、文件上传、短链复制与退出。处理失败时的 loading 和提示。
- **速查**　onBeforeMount 在挂载前运行。ref 在脚本用 .value。FormData.append 接收 File，浏览器负责 boundary。复制是异步操作。只用合成数据。
- **验收**　构建通过。FormData 字段为 file，成功展示短链，失败关闭 loading。记录匿名、演示身份、异常数据和复制失败。
- **判断**　页面拿到的 res.data 是谁包装的？
- **依据**　`mediahub-web/src/views/components/upload.vue:33-68`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`mediahub-web/src mediahub-web/index.html mediahub-web/vite.config.ts` · 示例 `mediahub-web/src/views/home.vue mediahub-web/src/views/components/upload.vue`
- **提交建议**　`feat(web): 验证首页和上传交互`
- **下一卡**　[D1](#d1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　服务端给了短链，但剪贴板权限被拒绝，可以提示已复制吗？

<details><summary>对照理由</summary>

- **核对**　不可以。等复制操作自身成功后再显示对应提示。

</details>
</details>

<a id="d1"></a>

## D1 MySQL 初始化

09 · 数据库辅助包 · 20 分钟 · AI 验收

- **场景**　服务启动时创建 MySQL 句柄，调用方负责确认连通性和关闭句柄。
- **链路**　配置 DSN 和上限 → mysql.Open → PingContext → Stats 与 Close
- **先猜**　设置最大连接数 7，启动后没发过查询，已经打开 7 条连接了吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　找统计中分别表示上限和当前值的字段。

</details>

<details><summary>猜完再看 · 测试原文第 9-25 行与本次动作</summary>

- **读行**　9-25
- **定位**　11/16,24
- **读法**　24 行同时要求上限为 7、当前打开数为 0。
- **起手**　只核对构造参数与 Stats 的对应关系，不给上传增加查询。
- **止步**　此处没有验证能登录真实数据库。

- **第一步**　只对照连接参数和 Stats。服务启动时显式 Ping，退出时关闭句柄。
- **速查**　database/sql 的 Open 可延迟建连。DB 自带连接池。PingContext 才能主动检查连通性，测试不需要真实数据库。
- **验收**　空 DSN 返回错误。虚构 DSN 设置最大连接数 7，实际打开连接数 0。测试结束由调用方关闭句柄。
- **判断**　对象初始化成功证明了什么？
- **依据**　`mediahub/pkg/db/mysql/mysql.go:13-30`
- **检查**　`python study.py D1 --check` · [测试](../testdata/acceptance/pkg/db/mysql/D1_test.go)
- **Git 范围**　`pkg/db/mysql go.mod go.sum` · 示例 `pkg/db/mysql/mysql.go`
- **提交建议**　`feat(mysql): 明确句柄生命周期`
- **下一卡**　[D2](#d2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　DB 非空且连接数为 0，能认定密码有效吗？

<details><summary>对照理由</summary>

- **核对**　不能。尚无成功连接或查询的证据。

</details>
</details>

<a id="d2"></a>

## D2 Redis 单客户端与进程生命周期

09 · 数据库辅助包 · 25 分钟 · AI 验收

- **场景**　go-redis Client 自己管理连接。应用进程共享一个 client，独立测试可自行创建并关闭 client。
- **链路**　配置 → NewClient → Ping → 调用方 Close
- **先猜**　NewClient 返回的两个 client 是同一个连接池吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　client 对象和连接可用性是两件事。

</details>

<details><summary>猜完再看 · 测试原文第 12-39 行与本次动作</summary>

- **读行**　12-39
- **定位**　12/20,21,26,35,38
- **读法**　测试为每次运行创建独立 miniredis，再从配置建 client。Ping 验证服务可达，defer 关闭 client。
- **起手**　先沿 `NewClient` 看配置如何变成 client，再区分构造成功和 Ping 成功。
- **止步**　测试只检查构造与连接，不接触共享进程级状态。

- **第一步**　实现 `NewClient(*config.Config)`，由每个服务入口持有返回的 client，并在退出时关闭。
- **速查**　go-redis Client 内含连接池。先用默认参数，只有负载数据支持时再调池大小。`Ping(ctx).Err()` 检查一次连接，不是构造器的副作用。
- **验收**　独立 client 使用测试地址并成功 Ping。调用方关闭 client，短链 cache 只持有命令接口。
- **判断**　为什么两个服务入口各自管理 client 能让资源归属更清楚？
- **依据**　`mediahub/pkg/db/redis/redis.go`
- **依赖**　`github.com/redis/go-redis/v9` 与 `github.com/alicebob/miniredis/v2`。验收只连接本地内存 Redis。
- **检查**　`python study.py D2 --check` · [测试](../testdata/acceptance/pkg/db/redis/D2_test.go)
- **Git 范围**　`pkg/db/redis go.mod go.sum` · 示例 `pkg/db/redis/redis.go`
- **提交建议**　`feat(redis): 管理进程级客户端生命周期`
- **下一卡**　[D3](#d3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　调用 `NewClient` 成功，能证明 Redis 服务端可达吗？

<details><summary>对照理由</summary>

- **核对**　不能。还要发 Ping 或其他命令观察实际连接。

</details>
</details>

<a id="d3"></a>

## D3 短链表唯一约束

09 · 数据库辅助包 · 20 分钟 · AI 验收

- **场景**　公开映射和用户映射需要各自明确去重范围。
- **链路**　建表 DDL → 单列唯一键与用户组合唯一键 → SQL 查询契约
- **先猜**　用户 7 和用户 8 都使用相同原始 URL，唯一约束应当覆盖哪些列？

<details><summary>卡住时看一条提示</summary>

- **提示**　分别写出公开表与用户表中的唯一键列。

</details>

<details><summary>猜完再看 · 测试原文第 10-34 行与本次动作</summary>

- **读行**　10-34
- **定位**　17/18,22,23,24,25,26,27,28,31,34
- **读法**　测试读取 DDL，检查公开短码和原始 URL 唯一，用户表按 user_id 与对应值组合唯一。
- **起手**　先把两张表的唯一键列写出来，再读创建和查询代码使用的条件。
- **止步**　不执行建库脚本。现有数据卷需要单独迁移。

- **第一步**　对照两张表的唯一约束与服务查询条件。短链 Redis 前缀归 cache adapter 管理，在 S3 验收。
- **速查**　单列 UNIQUE 与多列 UNIQUE 约束不同。用户表按 user_id 去重。迁移前要先处理重复行。
- **验收**　公开 short_key 和 original_url 各自唯一。用户表 user_id 与 short_key、original_url 分别组成唯一键。
- **判断**　为什么用户表的 original_url 不应跨用户全局唯一？
- **依据**　`sql/create_db.sql:1-29`
- **检查**　`python study.py D3 --check` · [测试](../testdata/acceptance/pkg/db/redis/D3_test.go)
- **Git 范围**　`sql` · 示例 `sql/create_db.sql sql/migrations/001_url_map_unique_indexes.sql`
- **提交建议**　`feat(db): 约束短链映射唯一性`
- **下一卡**　[S1](#s1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　用户表只对 short_key 单列加唯一约束，能让不同用户各自拥有相同 short_key 吗？

<details><summary>对照理由</summary>

- **核对**　不能。单列唯一会跨用户限制。当前定义使用 user_id 与 short_key 的组合唯一。

</details>
</details>

<a id="s1"></a>

## S1 Base62 与 URL 输入

10 · 短链服务端 · 25 分钟 · AI 验收

- **场景**　gRPC 请求带来原始 URL，服务需验证它并把数据库 ID 编成短 key。
- **链路**　URL → IsUrl → ID → Base62 key
- **先猜**　Base62 字符全在字母表里，能说明值不会溢出吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　手算 61、62、3844，再看 int64 的最大正数。

</details>

<details><summary>猜完再看 · 测试原文第 6-14,20-27 行与本次动作</summary>

- **读行**　6-14,20-27
- **定位**　8/12,20,25
- **读法**　第 12 行检查往返值，第 20 行带 query 的 URL 是已观察到的项目行为。
- **起手**　在 MediaHub 的 `pkg/utils` 补短链转换函数和 URL 判定，再运行 S1。
- **止步**　非法 Base62 字符的处理和溢出修复属于另一个契约变更。

- **第一步**　复刻字符表和转换，再对照 `IsUrl` 正则的边界。
- **速查**　余数索引每次取一位。`strings.IndexRune` 对未知字符会给 -1，当前转换不会显式拒绝。
- **验收**　S1 的往返与 URL 矩阵通过。将已观测缺陷留在复刻结果里单独说明。
- **判断**　非法字符映射为 -1 后，后续累积会怎样变化？
- **依据**　`mediahub_src/shorturl/shorturl/pkg/utils/base62.go:5-22`、`utils.go:5-9`
- **检查**　`python study.py S1 --check` · [测试](../testdata/acceptance/pkg/utils/S1_test.go)
- **Git 范围**　`pkg/utils` · 示例 `pkg/utils/shorturl.go`
- **提交建议**　`feat(shorturl): 复刻短码与 URL 校验`
- **下一卡**　[S2](#s2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　把 62 转成短码后再解码，应该回到几？
- **核对**　62。当前字符表中 62 编为两位 `f9`。

</details>

<a id="s2"></a>

## S2 SQL 存储接口

10 · 短链服务端 · 35 分钟 · AI 验收

- **场景**　短链用两张表隔离公开与用户记录，服务层通过一个接口读写映射。
- **链路**　公开标记 → 表选择 → 查重/插入/更新/查询/计数
- **先猜**　`sqlmock` 期望查 `url_map`，实现却查 `url_map_user`，会被发现吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　对照 SQL 字符串、参数和返回行，三者都要匹配。

</details>

<details><summary>猜完再看 · 测试原文第 20-50 行与本次动作</summary>

- **读行**　20-34,37-50
- **定位**　20/23,28,37,44,50
- **读法**　公开查询预期 `url_map`，用户生成 ID 预期 `url_map_user`。期望全部执行后再验证未消费项。
- **起手**　实现 entity、接口、factory，再逐条让 SQL 期望匹配。
- **止步**　唯一约束与事务冲突恢复属于当前实现。这里只验证 SQL 和参数，不启动真实 MySQL。

- **第一步**　只在 `services/shorturl/server/data` 做参数化 SQL。表名由固定常量选择。
- **速查**　`sqlmock` 不连接真实 MySQL。找不到记录返回 nil entity，创建时用事务写入 ID、短码与原始 URL。
- **验收**　查询、两表选择、事务创建、更新和计数 SQL 均符合 S2。调用所有 mock expectation。
- **判断**　为什么 URL 用占位符，而表名只能由固定常量选？
- **依据**　`mediahub_src/shorturl/shorturl/shorturl-server/data/url_map.go:19-108`、`url_map_factory.go:8-34`
- **检查**　`python study.py S2 --check` · [测试](../testdata/acceptance/services/shorturl/server/data/S2_test.go)
- **Git 范围**　`services/shorturl/server/data` · 示例 `services/shorturl/server/data/url_map.go services/shorturl/server/data/url_map_factory.go`
- **提交建议**　`feat(shorturl): 复刻映射 SQL 适配器`
- **下一卡**　[S3](#s3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　查询没有记录后返回 nil entity，调用方怎样决定插入映射？
- **核对**　调用方检查 entity 是否为 nil，再进入事务创建路径。

</details>

<a id="s3"></a>

## S3 Redis 注入、key 前缀与 TTL

10 · 短链服务端 · 25 分钟 · AI 验收

- **场景**　短链服务和 MediaHub 共用 Redis 基础设施，但各自 key 空间不同。
- **链路**　业务 key → ShortURLCache 前缀 → go-redis Cmdable → Redis
- **先猜**　ShortURLCache 加 `shorturl_` 前缀，调用方也传 `shorturl_f`，最后 key 会是什么？

<details><summary>卡住时看一条提示</summary>

- **提示**　决定 prefix 由 cache 统一加，还是由业务先拼好。

</details>

<details><summary>猜完再看 · 测试原文第 13-53 行与本次动作</summary>

- **读行**　13-39,43-53
- **定位**　13/20,28,31,34,37,43,47,51,52
- **读法**　cache 接收未加前缀的 `f`，Redis 里只应出现 `shorturl_f`。Get miss 返回 `redis.Nil`，真实连接故障不能伪装成 miss。
- **起手**　每个测试单独启动 miniredis 和 `goredis.NewClient`，把 cache 注入测试对象，清理时关闭 client。
- **止步**　不测试 Redis 进程级单例。client 的创建和关闭由服务入口负责。

- **第一步**　实现持有 `goredis.Cmdable` 与 prefix 的短链 cache。`Get`、`Set` 接收 context，TTL 统一用 `time.Duration`。
- **速查**　`redis.Nil` 仅表示 key 不存在。timeout、连接断开和服务错误都应原样返回。
- **验收**　S3 检查 `shorturl_f`、TTL、单前缀、miss 错误类型和真实连接错误。不得存在 `shorturl_shorturl_f`。
- **判断**　cache 已负责 prefix 时，业务层再拼 prefix 会造成什么结果？
- **依据**　`mediahub_src/shorturl/shorturl/shorturl-server/cache/redis.go:22-57`、`mediahub_src/shorturl/shorturl/pkg/db/redis/prefix.go:5-13`
- **检查**　`python study.py S3 --check` · [测试](../testdata/acceptance/services/shorturl/server/cache/S3_test.go)
- **Git 范围**　`services/shorturl/server/cache` · 示例 `services/shorturl/server/cache/cache.go services/shorturl/server/cache/redis.go`
- **提交建议**　`feat(shorturl): 接入短链 Redis 命名空间`
- **下一卡**　[S4](#s4)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　两个 adapter 都访问同一个 Redis 地址，能说明 key 不会碰撞吗？
- **核对**　不能。key 字符串与 namespace 才决定是否相同。

</details>

<a id="s4"></a>

## S4 生成公开与私有短链

10 · 短链服务端 · 40 分钟 · AI 验收

- **场景**　上传方给出 URL、用户 ID 和公开标记，服务返回可访问短链。
- **链路**　GetShortUrl → 校验 → 查重/生成 ID → SQL → injected cache → domain/key
- **先猜**　`UserID` 非零且 `IsPublic=true`，会选公开表吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　找 `isPublic` 被再次赋值的位置。

</details>

<details><summary>猜完再看 · 测试原文第 59-75,81-107,111-135,138-145,149-162 行与本次动作</summary>

- **读行**　59-75,81-107,111-135,138-145,149-162
- **定位**　59/65,74,86,91,97,100,106,114,121,124,127,133,141,144,152,155,160
- **读法**　每个子测试独立创建内存 Redis。业务层只拿到 Get/Set 接口，传 `f` 或 `user_f9`，cache 统一加 `shorturl_`。私有 URL 还把 user ID 放进路径。
- **起手**　把最小 cache 接口直接注入 service，再补返回 domain 和 key。
- **止步**　别把 Base62 字符表或公开权限改成自己的规则。

- **第一步**　实现 `GetShortUrl`。沿着数据库事务创建路径验证短码和 URL 写入后再写 Redis。
- **速查**　`IsPublic` 决定表和域名，非零 `UserID` 强制私有。私有业务 key 加 `user_`，短链 namespace 由 cache 单独加。
- **验收**　复用记录不创建新映射。新记录事务创建一次。实际 Redis key 分别是 `shorturl_f` 与 `shorturl_user_f9`，TTL 为正且不超过默认值。私有 URL 包含用户 ID 和短码。缓存写失败向调用方返回错误。
- **判断**　查重和插入分成两步，什么并发情况可能留下重复记录？
- **依据**　`mediahub_src/shorturl/shorturl/shorturl-server/server/server.go:34-90`
- **检查**　`python study.py S4 --check` · [测试](../testdata/acceptance/services/shorturl/server/S4_test.go)
- **Git 范围**　`services/shorturl/server pkg/config` · 示例 `services/shorturl/server/server.go pkg/config/config.go`
- **提交建议**　`feat(shorturl): 生成公开与私有短链`
- **下一卡**　[S5](#s5)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　缓存写入报错时，原方法会返回已有 domain 和 key 吗？
- **核对**　不会。返回错误。数据库写入可能已完成，Redis 写失败不会自动回滚它。

</details>

<a id="s5"></a>

## S5 缓存优先解析短链

10 · 短链服务端 · 40 分钟 · AI 验收

- **场景**　代理把短 key 交给服务，服务先查缓存，未命中再查数据库。
- **链路**　key → Base62 ID → cache → DB miss 查询 → 回填 → 次数更新
- **先猜**　缓存命中后仍需调用 `GetByID` 吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　分别数 cache hit 与 miss 两条路径上的数据方法调用。

</details>

<details><summary>猜完再看 · 测试原文第 65-88,92-123 行与本次动作</summary>

- **读行**　65-88,92-123
- **定位**　65/70,72,74,77,78,81,84,87,92,96,99,103,106,111,114,117,120
- **读法**　cache hit 不查数据库。miniredis miss 返回 `redis.Nil`，service 用 `errors.Is` 区分后直接查询数据库。Redis 断连错误必须直接返回。
- **起手**　先写空 key 与非法转换分支，再接 cache hit。
- **止步**　不使用额外 max ID 门槛缓存。短码解码后直接按 ID 查询数据库。

- **第一步**　实现 `GetOriginalUrl` 和 ID filter。确认 miss 的 cache key 与公开/私有数据选择。
- **速查**　服务更新访问次数失败会 warning 后仍返回成功。这个结果属于当前契约。
- **验收**　缓存命中跳过数据库。`redis.Nil` 触发查库、回填和计数。连接错误不触发数据库读取。空 key 与非法短码失败。
- **判断**　cache Set 失败时为什么连成功解析也无法返回？
- **依据**　`services/shorturl/server/server.go:85-130`
- **检查**　`python study.py S5 --check` · [测试](../testdata/acceptance/services/shorturl/server/S5_test.go)
- **Git 范围**　`services/shorturl/server` · 示例 `services/shorturl/server/server.go`
- **提交建议**　`feat(shorturl): 解析短链并回填缓存`
- **下一卡**　[S6](#s6)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　访问次数更新失败后，客户端能区分解析成功与计数失败吗？
- **核对**　不能。当前实现记录 warning 并清除错误，仍返回 URL。

</details>

<a id="s6"></a>

## S6 gRPC token 拦截器

10 · 短链服务端 · 25 分钟 · AI 验收

- **场景**　短链 RPC 需要验证调用 metadata，health Check 保持匿名可用。
- **链路**　incoming metadata → authorization → token → handler 或拒绝
- **先猜**　请求把 userID 放在 proto 字段里，没有 authorization metadata 能通过吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　proto 字段和 gRPC metadata 是两条输入路径。

</details>

<details><summary>猜完再看 · 测试原文第 13-37 行与本次动作</summary>

- **读行**　13-37
- **定位**　19/20,22,25,29,30,33,34,35,36
- **读法**　短链方法没 metadata 会在 handler 前被拒绝。health FullMethod 是显式豁免项。
- **起手**　在临时目录写虚构 token 配置，再检查 handler 计数。
- **止步**　stream interceptor 行为与 Unary 豁免差异单独说明，不增加 streaming 服务。

- **第一步**　按 gRPC UnaryServerInterceptor 签名实现完整方法名、metadata 和 token 判断。
- **速查**　`metadata.FromIncomingContext` 读入站 metadata。`strings.TrimPrefix` 只去掉精确的 `Bearer `。
- **验收**　缺 metadata、错误 token 不进 handler。正确 token 和 health Check 各进入一次。
- **判断**　把 authorization 放在请求消息里有什么接口边界问题？
- **依据**　`mediahub_src/shorturl/shorturl/shorturl-server/interceptor/auth.go:12-43`
- **检查**　`python study.py S6 --check` · [测试](../testdata/acceptance/services/shorturl/server/interceptor/S6_test.go)
- **Git 范围**　`services/shorturl/server/interceptor` · 示例 `services/shorturl/server/interceptor/auth.go`
- **提交建议**　`feat(shorturl): 校验 gRPC 调用凭据`
- **下一卡**　[S7](#s7)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　health Watch 走 streaming interceptor，也有 Check 的匿名豁免吗？
- **核对**　没有。当前 streaming interceptor 对所有方法都调用 token 校验。

</details>

<a id="s7"></a>

## S7 gRPC 服务装配与探活

10 · 短链服务端 · 25 分钟 · AI 验收

- **场景**　实现方法存在不代表 gRPC server 注册了短链服务和 health service。
- **链路**　依赖 → interceptor → ShortUrl service → health service → service registry
- **先猜**　构造一个 service 对象后，client 能自动发现它吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　调用 `GetServiceInfo` 查看注册表。

</details>

<details><summary>猜完再看 · 测试原文第 12-35 行与本次动作</summary>

- **读行**　13-35
- **定位**　13/15,16,20,22,25,29,30
- **读法**　测试用满足最小 Get/Set 接口的无操作替身，不启动监听，只读注册服务清单。
- **起手**　在独立构造函数中注册两个 service，并给 server 添加认证拦截器。
- **止步**　端口和进程启动留给 S8。

- **第一步**　提供可测试的 gRPC server 构造入口，由 main 负责 listener 与 Serve。
- **速查**　`grpc.NewServer` options 设置 server interceptor。proto 和 health 包分别注册 service。
- **验收**　S7 注册 ShortUrl 与 health 两个 service。无需外部端口。
- **判断**　为什么测试不应该只检查 `NewService` 返回非 nil？
- **依据**　`mediahub_src/shorturl/shorturl/shorturl-server/main.go:45-57`
- **检查**　`python study.py S7 --check` · [测试](../testdata/acceptance/services/shorturl/server/S7_test.go)
- **Git 范围**　`services/shorturl/server` · 示例 `services/shorturl/server/grpc.go`
- **提交建议**　`feat(shorturl): 注册 gRPC 与 health 服务`
- **下一卡**　[S8](#s8)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　服务注册表有 ShortUrl，能证明 token 正确时 RPC 成功吗？
- **核对**　不能。注册不证明请求能过认证或方法返回正确结果。

</details>

<a id="s8"></a>

## S8 本地短链 gRPC 闭环

10 · 短链服务端 · 40 分钟 · AI 验收

- **场景**　把短链生成、解析、认证、gRPC 线协议和 HTTP 跳转串起来。
- **链路**　client → bufconn → GetShortUrl/GetOriginalUrl → HTTP /p 或 /u → 302
- **先猜**　GetShortUrl 成功但 GetOriginalUrl 失败，能说往返闭环通过吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　从两次 client RPC 的输入一路写到最后返回的 original URL。

</details>

<details><summary>猜完再看 · 测试原文第 46-94 行与本次动作</summary>

- **读行**　46-64,76-94
- **定位**　46/51,57,63,64,76,79,81,83,86,87,90,93
- **读法**　请求走 bufconn。两次 RPC 都带虚构 token，最终要还原同一个 URL。
- **起手**　先让 server 注册和 client Dial 成功，再发一次生成与一次解析。
- **止步**　该测试用 fake store 和 miniredis。MySQL、Redis 真实部署在 P1/P2 另列。

- **第一步**　把 server 构造接到入口，再用 bufconn 验证生成与解析往返。
- **速查**　bufconn 是进程内 gRPC listener，不验证 TCP 端口、容器网络或配置挂载。
- **验收**　带有效虚构 token 的两次 RPC 往返同一个 URL。HTTP 路由把公开和用户短链转换为对应解析请求并返回 302。
- **判断**　这组 fake 闭环不能证明哪两类外部依赖可用？
- **依据**　`mediahub_src/shorturl/shorturl/shorturl-server/main.go:25-57`、`server/server.go:34-145`
- **检查**　`python study.py S8 --check` · [测试](../testdata/acceptance/services/shorturl/server/S8_test.go)
- **Git 范围**　`cmd services/shorturl/server` · 示例 `cmd/shorturl.go services/shorturl/server/grpc.go`
- **提交建议**　`feat(shorturl): 接通隔离 gRPC 闭环`
- **下一卡**　[P1](#p1)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　bufconn 往返通过后，能认定 Docker health probe 可用吗？
- **核对**　不能。Docker 探针、端口和容器运行需 P2 实测。

</details>

<a id="p1"></a>

## P1 构建上下文与配置

11 · 部署与复盘 · 20 分钟 · AI 实测

- **场景**　API、短链服务和前端分别打包，Compose 接通 MySQL、Redis 与 Nginx。
- **链路**　构建上下文 → 镜像 → 环境变量 → 健康依赖 → Web 入口
- **先猜**　主服务和短链服务共用一个 config 文件，能避免所有配置差异吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　先把相对路径在工作目录下展开成绝对路径。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　相对路径从进程工作目录展开。短链服务没有 www，但仍要找到它的配置文件。
- **起手**　分别画 API、前端和短链服务三个 build context 与最终文件布局。
- **止步**　排除真实配置。构建成功还没有验证容器运行。

- **第一步**　分别编写 API、短链服务和前端镜像，再用 Compose 连接 MySQL、Redis 和 Nginx。
- **速查**　COPY 的源路径相对于 build context。COPY --from 从构建阶段取产物。WORKDIR 影响运行时相对路径。敏感值由环境变量提供。
- **验收**　API 和短链镜像找到各自 YAML。Compose 只发布 Web 入口，数据库和 Redis 保留持久卷，服务器环境提供密钥。
- **判断**　为什么主服务与短链服务不应把配置文件路径默认为同一份？
- **依据**　`mediahub_src/Dockerfile:1-23`、`shorturl/shorturl/Dockerfile:1-15`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`deploy mediahub-web/Dockerfile mediahub-web/default.conf .dockerignore` · 示例 `deploy/compose.yaml deploy/Dockerfile.api deploy/Dockerfile.shorturl`
- **提交建议**　`build(container): 确认构建与挂载路径`
- **下一卡**　[P2](#p2)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　把真实配置复制到镜像后再在下一层删除，足够安全吗？

<details><summary>对照理由</summary>

- **核对**　不够。早先镜像层可能仍有内容，应从上下文排除并在运行时提供配置。

</details>
</details>

<a id="p2"></a>

## P2 容器探活

11 · 部署与复盘 · 25 分钟 · AI 实测

- **场景**　镜像构建完成后要确认主 HTTP 服务和短链 gRPC 服务都能从隔离环境探活。
- **链路**　宿主机端口 → 映射 → HTTP /health 或 gRPC health → 响应
- **先猜**　主服务 HTTP 探活成功，能证明短链 gRPC health 也成功吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　把进程存在、端口可达和响应契约分成三件事。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　仍可能端口映射错误、监听地址不对或协议不匹配。HTTP 记录状态和正文长度，gRPC 记录 health probe 结果。
- **起手**　分别启动主服务和短链服务，各请求一次健康接口。
- **止步**　没有启动条件就记未实测。不推送镜像。

- **第一步**　随 P1 交给 AI 做隔离构建和本机探活，确认两种入口的运行路径与预期相符。
- **速查**　docker build -t pixlink:study . 使用当前目录。docker ps 观察容器。docker logs 检查启动，配置只读挂载。不要用原仓库镜像中的开发配置。
- **验收**　记录主镜像 HTTP 状态与空体、短链镜像 gRPC health 结果和端口映射。前端独立镜像另查 /api 代理。未启动不得记通过。
- **判断**　两个 health probe 都通过，能证明 MySQL、Redis 和 COS 都可用吗？
- **依据**　`mediahub_src/Dockerfile:14-23`、`shorturl/shorturl/Dockerfile:7-15`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`Dockerfile mediahub-web/Dockerfile cmd/shorturl-server`
- **提交建议**　`build(container): 对齐容器入口和静态目录`
- **下一卡**　[P3](#p3)

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　探活通过但上传拿到 500，两个结果矛盾吗？

<details><summary>对照理由</summary>

- **核对**　不矛盾。探活没走对象存储和短链。

</details>
</details>

<a id="p3"></a>

## P3 收尾与证据清单

11 · 部署与复盘 · 20 分钟 · AI 实测

- **场景**　准备结束复刻，选一个最值得自己独立修复的真实缺口，并区分主服务和短链证据。
- **链路**　历史验收记录 → HTTP/gRPC 实测 → 已验证路径与空白 → 一项二开及其反例
- **先猜**　短链 bufconn 测试绿但容器 health 未运行，可以把短链部署写成完成吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　找证据中实际请求的路径和进程。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　只能确认进程内调用覆盖的分支，容器入口仍待验证。给它一个可复现的输入。
- **起手**　只选一条用户会遇到的失败，写下下一次如何复现与判定修复。
- **止步**　到此结束主线。不要为了填满路线启动扩展。

- **第一步**　根据 AI 汇总的数据库、短链、HTTP、gRPC 和容器实测结果，选出最值得二开的一项并说明原因。
- **速查**　git log --oneline 查看实际提交。git diff --cached --stat 核对将提交的范围。回看早期任务证据，不用重看整套课程。
- **验收**　汇总测试、构建、容器、HTTP health、gRPC health 和人工记录。列出最想改进的一项及回归依据。到此结束仓内路线。
- **判断**　哪项风险最值得做第一次独立二开？
- **依据**　`README.md:1-27`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`docs/progress.md`
- **提交建议**　`docs(study): 汇总复刻证据与差异`

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　明天想证明自己能独立修改，保留哪份证据更有用？

<details><summary>对照理由</summary>

- **核对**　保留未看答案时对新输入的预测、自己做的改动及实测差异，可以区分跟例与迁移。

</details>
</details>

<a id="x1"></a>

## X1 条件扩展，默认不启动

条件扩展 · 条件任务 · AI 实测

- **场景**　仅在明确决定扩展仓库外的服务后使用。当前只判断是否有足够的验收依据。
- **链路**　扩展目标 → 服务方契约 → 可判定的输入输出
- **先猜**　只拿到 proto 字段，可以推断短链应该几天过期吗？

<details><summary>卡住时看一条提示</summary>

- **提示**　把传输字段和业务规则分开。

</details>

<details><summary>猜完再看 · 观察方法与本次动作</summary>

- **读行**　-
- **读法**　不能。没有明确生命周期约定时先保持未开始。
- **起手**　列出缺少的一项服务契约。没有明确扩展目标就停下。
- **止步**　不启动服务开发，不计入主线。

- **第一步**　只有学习者明确扩展目标并取得额外契约后，再拆短链服务、代理、用户中心或定时任务。
- **速查**　proto 是消息与调用约定，DDL 是结构资料。两者都不能推出唯一性、过期、权限或恢复策略。
- **验收**　缺服务端契约时保留未开始。仓内路线无需 X1。
- **判断**　缺哪份服务契约会让验收失去独立依据？
- **依据**　`mediahub/services/shorturl/proto/shorturl.proto:16-19`
- **AI 复核**　核对实际行为和未覆盖项，未实测的部分单列。
- **Git 范围**　`docs/progress.md`
- **提交建议**　`docs(scope): 记录仓库外依赖`

</details>

<details><summary>隔天换例 · 先自己答</summary>

- **换例**　表里出现时间列，能直接确定单位和清理策略吗？

<details><summary>对照理由</summary>

- **核对**　不能。需要字段约定和过期规则。

</details>
</details>
