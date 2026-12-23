# G0 · HTTP 依据与本地观察

原仓库 `17e9bf8`，练习仓库起点 `b7231ec`。原模块声明 Go 1.20，练习模块声明 Go 1.27.3。以下探针实测全部使用 Windows amd64 和 Go 1.27.3。原项目与练习项目的完整启动流程都没有在这项实验中运行。

## 项目契约

原码相对 `mediahub_src/mediahub`。默认匿名。来源详见 [API 契约](../../mediahub_src/docs/replication/02-URL与API契约.md)。

| 场景 | 预期 | 证据 |
| --- | --- | --- |
| GET /health | 200，无正文，不查询业务依赖 | main.go 40–42 |
| GET /api/v1/home | 200，banners、images1、images2 长度 3、5、5 | routers/routers.go 8–12，controller/home.go 80–108 |
| POST /api/v1/file/upload | 缺 file 或内容非法返回 400 和 {}。存储或 RPC 失败 500 和 {}。成功 200，仅 url | controller/file.go 35–99 |
| GET / | www/index.html，文件存在时返回内容 | main.go 50–52 |
| 未匹配路径和错误方法 | FileServer 按路径找文件，无对应项时 404 | main.go 46–49 |
| OPTIONS 带或不带 Origin | 204，停止后续身份校验。Origin 非空时加跨域头 | middleware/cors.go 8–24 |
| 携带虚构身份 | 成功写入身份。上游 401 对应 401，上游 500 或解码错误对应 500，均空体 | middleware/auth.go 15–77 |

顺序为默认 Logger、Recovery、全局 Cors、Auth、命中处理器或静态兜底。框架可能在匹配阶段直接返回重定向。用户中心、COS 和短链服务都属于外部依赖。

## 隔离探针实测

[同一份探针](../testdata/acceptance/probe/G0_test.go) 只挂空处理器与临时静态目录，不复制项目实现。2026-12-15 实测如下。

| 请求 | Gin 1.10.0 | Gin 1.12.0 |
| --- | --- | --- |
| GET /probe | 200 空体 | 200 空体 |
| GET /probe/ | 301 /probe | 301 /probe |
| POST /submit/ | 307 /submit | 307 /submit |
| POST /probe | 404 | 404 |
| GET /sample.txt | 200 fixture | 200 fixture |
| GET /missing | 404 | 404 |
| OPTIONS /probe | 404 | 404 |

练习仓库运行 `python study.py G0 --check` 使用当前版本。对照旧版时，在练习仓库根的 PowerShell 中执行下面的命令。只运行探针。

```powershell
go -C ../mediahub_src/mediahub test -mod=readonly -count=1 -v ../../mediahub/testdata/acceptance/probe/G0_test.go
```

核对结论时注意探针没有 Cors。原项目的预检行为应在 G2.1、G2.2、A2 分别核对响应、短路和装配。
