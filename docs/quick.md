# 按问题查 API

运行 `python study.py --quick logrus` 查一个主题，或 `python study.py --find 轮转` 找对应卡。下面是可选调用示例，省略包声明、导入和部分错误处理。能继续实现就停。测试、临时目录、替身和实验由 AI 负责。

## G1.1 · Gin / httptest · 不开端口如何试一次请求

已有处理器 h 时，试下面三行。请求没有经过真实网络。

```go
w := httptest.NewRecorder()
h.ServeHTTP(w, httptest.NewRequest("GET", "/demo", nil))
fmt.Println(w.Code, w.Body.Len())
```

`gin.New()` 提供空引擎。`gin.Default()` 额外带日志和恢复中间件。探活只看两件事，状态码与实际字节数。遇到 404 先核对引擎、方法、完整路径。

## G1.2 · RouterGroup / Routes · 前缀重复或漏写

`group := engine.Group("/shop")` 后给子组 `group.Group("/v2")` 注册相对路径 `/orders`，完整路径是 `/shop/v2/orders`。`engine.Routes()` 能列出每项 Method 和 Path。看到不符就回到第一次拼错前缀的位置。

## G1.3 · 静态文件 / NoRoute / ServeFile

`http.FileServer(http.Dir("assets"))` 返回 http.Handler，按请求路径查文件。`gin.WrapH(h)` 把 http.Handler 转成 gin.HandlerFunc。`http.ServeFile(w, r, name)` 发送指定文件。相对路径从进程当前目录算起。能区分显式根路由与未匹配请求即可。

## G1.4 · Run / 启动入口 · 单测绿但实际 404

先看运行入口最终对哪个引擎调用 Run。再对照测试拿到的值。启动后用 `curl.exe -i http://127.0.0.1:8080/health` 查看首个响应。端口按实际配置。不要开启自动跟随重定向。

## G2 · 中间件 / CORS / Abort / Next

给两层中间件各记一次进入和退出。外层调用 `c.Next()`，正常应见外进、内进、内出、外出。`c.AbortWithStatus(code)` 阻止余下链，当前函数中的下一行仍能执行。核对预检时同时看状态与下一层调用次数。

## G3 · JSON / rand.Perm / 切片

`ids := rand.Perm(8)[:4]` 从 8 个下标中无放回取 4 个。`ids[:2]` 与 `ids[2:]` 不会重复选中下标。如果池里的值本身重复，仍可能重复显示。测试集合、数量和字段名，别固定结果顺序。

## I1 I2 · interface / 工厂 / io.Reader

`var _ io.Reader = (*bytes.Buffer)(nil)` 只做编译期检查。`bytes.NewBufferString("ab")` 可以传给只需要 io.Reader 的函数。读一次后位置已变化。需要把同一内容交给两个消费者时，分别用 `bytes.NewReader(data)`。接口返回类型也要逐字匹配。

## U1 · image.Decode / MD5 / Base64

图片格式由已注册的解码器和输入内容决定。用于注册的空白导入必须出现在生产包。`image.DecodeConfig` 只读尺寸等元数据，不能证明全部像素可解码。`d := md5.Sum([]byte("abc"))` 得到 16 字节。`hex.EncodeToString(d[:])` 和 `base64.StdEncoding.EncodeToString(d[:])` 表示同一份原始摘要，分别用于命名和请求头。

## G4 · multipart / FormFile / boundary

`multipart.NewWriter(&buf)` 创建表单，`CreateFormFile("avatar", "demo.png")` 得到写入端。写完调用 `Close()` 补最后一段边界。请求 Content-Type 取 `FormDataContentType()`。本项目字段是 file。只写 multipart/form-data 而丢掉 boundary 会导致合法图片也解析失败。

## G5 · 301 / 307 / 404 / 405

`w.Header().Get("Location")` 观察重定向目标。用同一个请求分别交给 recorder 和默认 HTTP Client，后者可能自动跟随跳转。方法不匹配还会受 Gin 默认设置、静态文件和预检影响。先看 [G0 观测](baseline.md)。

## C1 · Viper / YAML / mapstructure

独立探针只需一个配置值。`v := viper.New()`，`v.Set("demo.port", 1234)`，观察 `v.GetInt("demo.port")`。接文件时依次辨认文件路径、解析类型、读取错误、结构映射。YAML 没后缀时需要显式类型。`mapstructure` 决定字段别名，`json` 标签不能替代它。

## C2 · os.Exit / 子进程

`exec.Command(os.Args[0], "-test.run=^TestChild$")` 只运行子测试。用临时路径与环境标记区分父子。`CombinedOutput()` 收集输出，分别判断退出状态、诊断文本和是否 panic。不要让子进程再次无条件创建子进程。

## L0 L1 · Logrus / Logger / Entry · 只观察一条日志

只在日志阶段需要 `github.com/sirupsen/logrus`。在独立练习里试这几行。

```go
var buf bytes.Buffer
base := logrus.New()
base.SetOutput(&buf)
job := base.WithField("job", "resize")
job.Debug("hidden")
job.Info("ready")
fmt.Print(buf.String())
```

默认会看到 ready 与 job=resize，看不到 hidden。只加一行 `base.SetLevel(logrus.DebugLevel)` 放在输出前再试。能解释两次差异即可停。下一步才需要项目的 ILogger。

## L2 · WithFields / Entry · 共享和复制

`child := base.WithFields(logrus.Fields{"batch": 7})` 后，分别执行 `base.Info("parent")` 和 `child.Info("child")`。只有后者带 batch。再更换底层输出，观察两者写向哪里。比较字段、输出、项目 caller 开关三种状态的归属。

## L3 · runtime.Caller / skip · 行号不对

`_, file, line, ok := runtime.Caller(0)` 返回当前调用位置。包一层函数再试 0 和 1。先画调用栈再算 skip。不要假设包级方法会比实例方法多经过一层。开启自定义 caller 后，先用固定文件名验证字段传递。

## L4 · Hook / Fatal / Panic

把标准库 log 和 logrus 的输出各指向一个 buffer，退出时恢复原 writer。`Hook.Levels()` 选级别，`Hook.Fire(entry)` 观察日志。`Entry.Log(logrus.FatalLevel, ...)` 与 `Entry.Fatal(...)` 的进程退出语义不同。先看真正调用的符号。

## L5 · lumberjack / rotate / RWMutex

`io.Writer` 只承诺写入。lumberjack 在首次写时建文件。测轮转时先写短消息，再写没有超过单条限制但会超过剩余空间的消息。对比缓存查询与创建之间是否释放锁。切勿用真实日志路径。

## L6 · race / WaitGroup / CGO

`wg.Add(1)` 放在启动 goroutine 前，结束时 `defer wg.Done()`，主体 `wg.Wait()` 后再读缓冲区。`go env CGO_ENABLED` 为 0 时不能直接跑竞态检测。区分并发写日志、并发改配置和缓存重复创建。

## E1 E2 · error / omitempty / 切片

`errors.New("bad").Error()` 提供文本，`json.Marshal` 只序列化公开字段。`b := a` 共享切片底层数组，`b := append([]error(nil), a...)` 复制元素。替换第一个元素再读原集合，能直接看出差异。

## A1 A2 · Auth / httptest.Server / HTTP client

`srv := httptest.NewServer(handler)` 分配回环地址，用完 `defer srv.Close()`。测试配置只指向 srv.URL。记录方法、路径、调用次数和虚构身份，避免记录请求头。上游无用户、网络故障和 JSON 解析失败是不同情形。

## U2 U4 · fake / 调用顺序

用一个切片记录动作名。让第一个替身返回预设错误，切片应只有 storage。再让它返回预设 URL，检查后续替身收到的正是该值。涉及多 goroutine 时用锁或原子变量保护记录。入口约定见 [接口说明](interfaces.md)。

## U3 · COS / CRC64 / verification failed

本地服务器成功响应前需读完请求体。`crc64.Checksum(body, crc64.MakeTable(crc64.ECMA))` 计算校验值，将无符号十进制值写入 `x-cos-hash-crc64ecma`。这和请求中的 Content-MD5 分属两个方向。核对 SDK 版本、对象名、HTTP 原始路径、返回 URL 四项。

## U5 · 限制 / Deadline / 取消

`ctx.Deadline()` 的第二个值表示是否有截止时间。`context.WithTimeout` 应配套 cancel。测试进程的 `-timeout` 限制整个测试，不会把 deadline 自动传给下游。复刻事实与后续加固分开。

## R1 R3 R5 · sync.Pool / sync.Once / ClientConn

`Pool.Get()` 可以返回新对象。`Put` 不保证下一次命中，也不提供统一关闭。`sync.Once.Do` 让初始化执行一次。所有依赖该初始化的读取都要考虑同步。gRPC 的 ClientConn 本身允许并发调用。先解释状态再讨论优化。

## R2 R4 R6 · gRPC / bufconn / proto / metadata

先识别三个角色。proto 描述消息和方法，生成 client 负责调用，ClientConn 承载 RPC。`bufconn.Listen` 可把测试服务接到内存，`metadata.FromIncomingContext(ctx)` 从服务端观察字段。R6 需要原客户端按地址连接时改用回环端口。见 [R4 工具](interfaces.md)。

## F1 F2 F3 · Vue / Axios / FormData / Vite

本地替身用 `python testdata/web/mock.py`，仅监听 127.0.0.1:8080。练习前端开发 API 基址使用 `http://127.0.0.1:8080/api`。`python testdata/web/mock.py --status 413` 模拟上传失败，首页仍可读取。先停止占用同端口的练习后端。浏览器 Network 对照 method、path、file 与响应字段。只传小型合成数据。Ctrl+C 停止。

## D1 D2 D3 · database/sql / Redis / DDL

`sql.Open` 只构造句柄。`db.Stats()` 观察连接数。Redis 的 `Ping(ctx).Err()` 说明一次探测结果。D1–D3 核对数据库和 Redis 的接线，再进入短链服务。

MySQL 使用 `mysql.Open(*config.Config)` 构造句柄，调用方负责 `PingContext` 和 `Close`。空 DSN 返回配置错误。虚构 DSN 只能证明句柄和连接池参数已构造，不能证明数据库可连。

Redis 使用 go-redis client，由服务入口创建并在退出时关闭。client 自己管理连接池。测试用 miniredis 和独立 `NewClient`。短链 adapter 自己加 `shorturl_`，业务 key 不重复加前缀。

DDL 对公开 short_key 和 original_url 分别设唯一键。用户表按 user_id 与 short_key、original_url 组合唯一。旧数据库卷不会自动重放初始化 SQL，需要检查重复数据后运行迁移脚本。

## S1 · Base62 与 URL

短码字符表决定余数到字符的映射。先用往返测试检查 `ToBase62` 与 `ParseBase62`。解析会拒绝空值、非法字符和 int64 溢出。`IsUrl` 只接受 HTTP 和 HTTPS。

## S2 · database/sql 适配器

`sqlmock.New()` 提供不连接数据库的 `*sql.DB`。用 `ExpectQuery`、`ExpectExec`、事务和 commit expectation 锁定 SQL 与顺序。表名来自固定常量，值使用占位符。`sql.ErrNoRows` 映射为 nil entity。

## S3 · Redis KV adapter

`ShortURLCache` 持有 `goredis.Cmdable` 和自己的 prefix。`Get(ctx, key)` 与 `Set(ctx, key, val, ttl)` 都加且只加一次 prefix，`ttl` 为 `time.Duration`。保留 `redis.Nil` 供 service 判断 miss，连接和超时错误照常返回。没有外层 CacheFactory 或 `Destroy()`。

## S4 S5 · 短链生成与解析

service 只依赖 Get/Set 最小接口，cache 由装配处创建后注入。生成路径先按 `UserID` 决定 private，再查原 URL。新记录在一个事务中写入 ID、Base62 短码和原始 URL。解析路径用 `errors.Is(err, redis.Nil)` 判断 miss，再查库、回填和计数。Redis 连接错误直接返回。访问次数失败记录 warning。私有短链 URL 带 user ID 路径段。

## S6 S7 · gRPC auth 与装配

`metadata.FromIncomingContext` 读取入站 `authorization`。Unary health Check 有明确豁免。`grpc.NewServer` 的 interceptor 和 service 注册都要在可测试构造函数中完成。`GetServiceInfo` 只证明注册，不能证明 RPC 业务成功。

## S8 · bufconn 闭环

`bufconn.Listen` 把 gRPC client 和 server 放进同一进程。它适合验证 proto、metadata、认证、生成和解析的调用链。HTTP handler 另验 /p 与 /u 的 302。它不覆盖 TCP 端口、Docker 网络、MySQL、Redis 或配置挂载。

## P1 P2 P3 · Docker / WORKDIR / COPY

先画 build context 到最终镜像的路径映射。`COPY --from` 读取上一构建阶段。`WORKDIR` 影响相对路径。核查 .dockerignore 和运行时环境后再构建。浏览器资源、探活和真实依赖分别验收。

API 镜像包含 `/app/mediahub` 和 `/app/config/mediahub.yaml`。短链镜像包含 `/app/shorturl-server` 和 `/app/config/shorturl.yaml`，同时提供 gRPC health 与 HTTP redirect。Compose 通过环境变量注入密钥，前端镜像只发布 Nginx 入口。

## Git · AM / untracked / staged

`python study.py G1.3 --git` 只刷新提交命令。AM 表示暂存新增文件后，工作区又有修改。`git diff` 看工作区相对索引，`git diff --cached` 看索引相对 HEAD。两者都不显示未跟踪文件正文。见 [分阶段 Git 清单](git.md)。
