# 发布前验证

从包含 go.mod 和 package.json 的独立源码副本运行。使用 Node.js 24（最低 22.12.0）、npm、Go 1.27、Python 3.12 或更高版本。Docker 验证需要 Docker Compose。只使用 example 或临时库，保持项目目录没有私人配置。不要用 Python 的 `-O` 选项，以保留测试断言。

## 构建与回归

在 Windows PowerShell 中运行以下命令，每一步失败都应先排查。

```powershell
$env:VAULT_DIR = (Resolve-Path example).Path
$env:HOST = '127.0.0.1'
$env:PORT = '18480'
npm ci --ignore-scripts
npm test
npm run build
go test -count=1 -cover .
go vet .
go build -trimpath -o ObsiWiki-dev.exe .
.\ObsiWiki-dev.exe check
python scripts/release.py --check
docker compose config --quiet
```

Vite 构建会生成 Go 嵌入的前端和拼音表。Linux 在完成前端构建后可用 `go build -trimpath -o wiki .`，将下列命令中的程序路径换成 `./wiki`。有 C 编译器时再执行 `CGO_ENABLED=1 go test -race -count=1 -cover .` 检查并发读写。

## 浏览器与性能

以下脚本仅在临时目录生成测试笔记，自动选择本机端口，结束时关闭自己启动的程序。浏览器测试需要可选的 Python Playwright 包和 Edge。也可安装 Playwright Chromium 并省略末尾的 msedge。

```powershell
python -m pip install playwright
python scripts/browser_smoke.py .\ObsiWiki-dev.exe msedge
python scripts/performance.py .\ObsiWiki-dev.exe 100 1000 5000
```

- 浏览器验证桌面和窄屏的首页切换、键盘搜索、草稿排除、图片预览、反向引用、编辑后自动刷新和减少动态效果偏好下的操作。任意断言失败或页面脚本报错都会返回非零退出码。
- 性能脚本每档输出一行 JSON。笔记约 1.65 KB，分为 20 个目录，每篇带一条链接。启动测量从创建进程到本机 TCP 可连接。索引、常见词、唯一词、单篇正文各测 50 次，另用 6 个并发连接完成 240 次混合请求。计时含本机 HTTP 传输与响应体读取，不含浏览器渲染。P95 采用向上取整的顺序统计量，P100 为最大值。写入到正文接口更新每档采样一次，受两秒扫描周期影响。
- 比较版本时在同一机器、相同数据规模重复运行，保留原始 JSON。不要将这组数据外推成公网吞吐量、长时间稳定性或大图加载性能。

## 容器与发行包

使用空闲端口与独立项目名，避免与其他实例冲突。例如在 Linux 源码目录执行以下命令。

```sh
export WIKI_PATH=./example WIKI_PORT=18481 COMPOSE_PROJECT_NAME=obsiwiki-test
docker compose config --quiet
docker compose up -d --build
docker compose exec -T obsiwiki /wiki check
docker compose exec -T obsiwiki /wiki healthcheck
curl -fsS http://127.0.0.1:18481/api/index
docker compose restart obsiwiki
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:18481/api/version
docker compose down
```

确认示例库有 5 篇笔记，检查报告无异常。若要验证热更新和图片，请挂载独立的示例库副本，避免改动发行清单校验的样本。

正式打包前用 `python scripts/release.py --output <新目录>` 隔离构建。验证两个 ZIP 均可解压，Windows 包内有程序、示例、许可、配置说明和管理脚本。源码包文件应与发行清单完全一致。先检查示例启动与关闭，再决定是否发布。
