# 测试入口与依赖

AI 执行验收和排障。学习者读测试先找谁发起调用，再找哪个条件触发报错，把它翻成期望。比如 `if rec.Body.Len() != 0` 进入报错分支，期望就是正文长度等于 0。先理解这一对，再按需回看准备数据和替身。原程序结构见 [文件地图](../../mediahub_src/docs/replication/01-项目结构与文件地图.md)。

## 离线加载

专注页从卡片的「读行」读取片段。「定位」斜杠前是金色起点，后面是可点选的关键证据行号。点中只说明找到了预设线索，其他行也可能有价值。测试改行后要同步更新这两个字段和读法。

每张 Go 卡在 [测试库](../testdata/acceptance) 按包路径和卡号组织。例如 `python study.py G1.1 --check` 用 Go 的 `-overlay` 将探活测试临时映射到 pkg/router，同包执行且不往生产目录复制文件。G0、R2 作为独立实验直接运行测试文件。工具只选择本卡测试函数，逐个确认启动与通过。每次用独立进程隔离全局配置和客户端池。

Go 通常把包级测试放在生产包旁边，`pkg/router/router_test.go` 本身符合惯例。这里为 47 张卡统一收进 testdata，是为了将练习验收与学习者的日常 `go test ./...`、业务包目录分开。runner 用 overlay 临时映射，测试仍编译为目标包并可访问未导出的实现，不复制进生产目录。原探活测试随 G1.1 先落在包旁，之后按统一布局迁到 `testdata/acceptance/pkg/router/G1.1_test.go`，断言没有放宽。

普通 `go test -mod=readonly ./...` 会忽略 testdata。阶段末用 `python study.py G5 --through` 逐卡重放并运行常规 Go 回归。单卡用 `--check`。AI 随 G2.1 验 G2.2，随 G4.2 验至 G5，随 C1 验 C2，随 L5 验 L6，随 U3 验 U4，随 P1 复核 P2。按卡面执行这些配套检查，单次 `--check` 只跑指定卡。浏览器、容器、实际入口等另行核对。未具备实测条件时保留未验证状态。

工具自身的回归由 AI 在仓库根目录执行 `python -B -m unittest discover -s testdata -p "test_*.py"`。Go 用例按卡隔离。U1 通过后另用 `go list -mod=readonly -deps ./cmd` 检查生产入口能否看到标准格式包。测试为生成样本导入这些包，可能掩盖解码器未注册。提示只代表依赖线索，还需用预制图片在无测试导入的进程验证。

| 返回码 | 含义 | 动作 |
| --- | --- | --- |
| 0 | 所选自动检查通过，或只读命令成功 | AI 仍需核对实际入口和未覆盖项 |
| 1 | 测试运行后失败或检查命令报错 | 只把与目标行为匹配的失败记作红灯 |
| 2 | 准备失败、编译错误或需要 AI 另行实测 | 看提示，不要把它记成断言失败 |

`--through` 遇到需实际观察的卡会列出并跳过，首个自动检查失败时停止。AI 对照卡面另行验收。默认关闭模块下载并用 `-mod=readonly`。只在对应任务需要时按卡安装依赖，随后复核 go.mod 与 go.sum。Windows 若 `CGO_ENABLED=0`，常规检查仍可运行。`--race` 另需 CGO 与支持的 C 工具链，未运行应如实记录。不要在测试里加载个人配置。

## 本地约定与设计自由

原项目没有独立的测试入口。以下是为练习提供的默认调用方式。若学习者选择其他设计，AI 只调整测试接线，保持外部判据不变。原模块名 `mediahub`，本仓库 `github.com/dinghen/PixLink`。

| 卡片 | 默认入口 | 要保留的约束 |
| --- | --- | --- |
| G1.1 至 G5、A2 | `pkg/router.Setup(*gin.Engine)` | 注册在传入的引擎，静态测试提供工作目录下的 www |
| G1.4 | `cmd` 包 main 的 `newEngine() *gin.Engine` | 不启动监听。另查 main 调用同一路径，做一次实际探活 |
| G2.2、A1 | `middleware.Cors()`、`middleware.Auth()` | 返回 gin.HandlerFunc。G2 计数替身与 A1 真实身份调用分开 |
| I1、I2、U1 | `pkg/storage` 的 Storage 和 StorageFactory，`pkg/utils` 的 IsImage 和 MD5 | 签名见原包及预制测试 |
| G4.2、U2、U4 | [测试适配器](../testdata/acceptance/upload_adapter.go) | 存储与短链可替换，早期无需真实 SDK |
| C、L、E、D、R | 按原包名和公开签名 | 详细参数可直接点卡片中的测试，避免抄原实现 |
| R6 | `controller.NewController(sf, logger, config)` 的 Upload | 本地 HTTP 和 gRPC 经真实适配器，另查入口装配 |

默认适配器只在三张上传卡运行时加载，期待学习者选择的上传入口满足以下签名。G4.2 只验证存储失败时停止，U2 再完成成功分支。

```go
func NewUploadHandler(sf storage.StorageFactory, shorten func(string, int64, bool) (string, error)) gin.HandlerFunc
```

若采用其他构造方式，AI 在测试库的 `upload_adapter.go` 里调整 `studyUpload` 的接线，保留行为断言。适配器只调用学习者的实现，不补业务逻辑。R6 走完整 Controller，保留前面验证过的处理逻辑。选择其他装配结构时由 AI 对齐 R6 的构造调用。

## R4 才需要的生成工具

从原始 `services/shorturl/proto/shorturl.proto` 查包名、字段编号和两条 RPC。生成文件无需手写。准备时检测到本机有 protoc 和 protoc-gen-go-grpc，PATH 中没有 protoc-gen-go。只在 R4 安装缺的工具，下面给出与原项目接近的一组版本。先确保 Go 的 bin 目录在 PATH 中。

```sh
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.1
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0
```

在练习仓库 `services/shorturl` 目录，确认自己准备的 proto 正确后再运行生成命令。它会更新同名生成文件。

```sh
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/shorturl.proto
```

## 验收材料自检范围

准备时对照原仓库 `17e9bf8` 的相应包，测试只在临时目录中替换导入路径和装配入口。启动测试用原 main 的路由片段构造隔离引擎。G4.2、U2、U4 通过临时测试桥把原版 gRPC 调用转给替身。U3、R6 连接本地模拟端点。静态目录两例按练习仓库的 Go 版本使用 t.Chdir，原模块声明为 Go 1.20，对照这两例时关闭 vet。未使用原开发配置，未连接云服务。

这些对照验证了测试的预期。学习者实现的实际状态以 [进度](progress.md) 为准。
