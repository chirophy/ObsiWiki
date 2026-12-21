# ObsiWiki

把 Obsidian 笔记目录变成可搜索的知识库。继续用 Obsidian 写 Markdown，保存后网页自动刷新，无需数据库。

参阅[完整配置参考](CONFIG.md)，了解站点 YAML、笔记属性、地址优先级、旧链接兼容和升级步骤。

## 快速开始

Windows 用户可从 [GitHub Releases](https://github.com/chirophy/ObsiWiki/releases/latest) 下载压缩包，浏览随包提供的 5 篇示例笔记。服务器可直接用 [Docker Compose](#docker-compose) 部署 [Docker Hub 镜像](https://hub.docker.com/r/chirophy/obsiwiki)。启动后在本机访问 [http://127.0.0.1:8138](http://127.0.0.1:8138)。

### Windows x64

下载文件名以 `windows-amd64.zip` 结尾的压缩包，双击 `ObsiWiki.exe` 即可试用。按 Ctrl+C 停止服务。

要使用自己的笔记，请在解压目录打开 PowerShell，将路径改为准备发布的目录后执行以下命令。

```powershell
$env:VAULT_DIR = 'D:\WikiPublic'
.\ObsiWiki.exe
```

也可以在解压目录用 PowerShell 管理后台服务。默认读取 example，端口为 8138，相对路径以脚本目录为准。

```powershell
.\manage.ps1 start -Vault 'D:\WikiPublic'
.\manage.ps1 status
.\manage.ps1 restart -Vault 'D:\WikiPublic'
.\manage.ps1 stop
```

启动时自动打开浏览器，可加 `-NoBrowser` 关闭此行为。重复启动会复用同一路径的运行程序，换库请用 restart 并指定目录。可用 `-Port 8139` 更改端口，管理时也要指定同一端口。脚本只管理本机回环地址上的同路径程序。启动错误记录在同目录的 `ObsiWiki-端口号.log`，下次启动时覆盖。

### Docker Compose

[chirophy/obsiwiki](https://hub.docker.com/r/chirophy/obsiwiki/tags) 支持 Linux AMD64 和 ARM64。默认使用 `chirophy/obsiwiki:latest`，也可以固定到 `chirophy/obsiwiki:1.0.0`。镜像只包含程序和前端资源，笔记和附件保存在宿主机。

> ObsiWiki 没有内置登录。请只挂载准备公开的笔记和附件。默认端口仅绑定本机，公网部署时请配置反向代理和访问控制。

#### 首次部署

在已安装 Docker 和 Compose v2 或更高版本的 Linux 主机上，使用有权限的账户在新目录中执行以下命令。已有部署请直接跳到[更新镜像](#更新镜像)，避免覆盖配置。

```sh
mkdir -p /opt/obsiwiki/vault
cd /opt/obsiwiki
curl -fsSL https://raw.githubusercontent.com/chirophy/ObsiWiki/main/compose.hub.yaml -o compose.yaml
cat > .env <<'EOF'
WIKI_VERSION=latest
WIKI_PATH=./vault
WIKI_PORT=8138
SITE_TITLE=ObsiWiki
EOF
```

将 Markdown 笔记、图片和可选的 `.obsiwiki.yaml` 放到 `/opt/obsiwiki/vault`，或把 `WIKI_PATH` 改为已有发布目录的绝对路径。目录必须存在，容器用户 `65532:65532` 需要目录遍历和文件读取权限。[镜像版 Compose 配置](compose.hub.yaml) 会将该目录只读挂载到 `/vault`。

```sh
docker compose config --quiet && docker compose pull && docker compose up -d
docker compose ps
curl --retry 5 --retry-all-errors -fsS http://127.0.0.1:8138/api/version
```

如果修改了 `WIKI_PORT`，请同步调整访问和检查地址。保存笔记后索引自动刷新，无需重启容器或重新构建镜像。

#### 更新镜像

先备份笔记目录、`.env` 和 `compose.yaml`。跟随 `latest` 时直接执行以下命令。固定版本时，先把 `.env` 中的 `WIKI_VERSION` 改为目标版本号（如 `1.0.0`，不带 `v`）。

```sh
cd /opt/obsiwiki
docker compose pull && docker compose up -d
docker compose ps
docker compose images
```

更新会沿用原挂载目录和配置。回退时将 `WIKI_VERSION` 改回之前可用的固定版本，再执行相同命令。按镜像摘要回退及故障排查请参阅 [Docker 部署与更新](DOCKER.md)。

### 从源码构建 Docker 镜像

下载文件名以 `source.zip` 结尾的源码包。在解压目录将 `.env.example` 复制为 `.env`，设置笔记目录 `WIKI_PATH` 和本机端口 `WIKI_PORT`，然后运行以下命令。

```sh
docker compose up -d --build
```

执行 `docker compose down` 停止服务。笔记目录以只读方式挂载。

升级时将新源码解压到独立目录，沿用原来的笔记目录和端口。使用绝对路径配置 `WIKI_PATH`，确认备份后再停止旧项目并启动新项目。若新版本无法启动，关闭新项目，在旧目录运行 `docker compose up -d`。不要把笔记放进会被替换的源码目录。

### Debian 本地图片

两种部署方式都支持本地图片。将准备发布的 Markdown 和图片一起放入服务器目录，例如 `/srv/obsiwiki/vault`。在部署目录的 `.env` 中设置以下内容，保留已有的其他配置。

```dotenv
WIKI_PATH=/srv/obsiwiki/vault
WIKI_PORT=8138
```

```sh
docker compose config --quiet
docker compose up -d
curl -fsS http://127.0.0.1:8138/api/version
```

默认只监听服务器本机。整个目录只读挂载到 /vault，图片无需打包或配置图床。比如库内的 `附件/设备 图.png`，可写 `![[附件/设备 图.png|640]]` 或 `![设备](/附件/设备%20图.png)`。也支持相对笔记的路径。Linux 文件名区分大小写，重名图片建议写全路径。支持 PNG、JPG/JPEG、WebP、GIF、AVIF。已索引图片即使只被草稿引用也可能公开，请将私密附件放在挂载目录外。

点击正文图片打开灯箱，用滚轮或按钮缩放，放大后拖动，双击切换缩放，按 Esc 或点击空白处关闭。外链图片需要手动加载。

## 双向链接

例如在 `Unraid/软件.md` 中写 `[[Unraid/硬件|硬件配置]]`。软件页底部会显示「本文引用」，硬件页会自动出现「引用本文」，点一下即可返回。若硬件页也写了 `[[Unraid/软件]]`，两边都合并显示为「互相引用」。保存后等待索引刷新即可。

支持 `[[笔记#小节|别名]]`、`![[笔记]]`、Markdown 相对链接和站内笔记地址。只统计直接引用，排除重复链接、自链、代码示例和未发布笔记。优先匹配同目录文件，再匹配库内路径和唯一后缀。同名笔记建议写完整路径。Notion 网址仍按外链处理，不会自动转换。

## 知识库健康检查

在 Windows 程序目录运行以下 PowerShell 命令。将示例路径换成需要检查的笔记目录。

```powershell
$env:VAULT_DIR = 'D:\WikiPublic'
.\ObsiWiki.exe check
```

Debian 在已有 Compose 部署目录运行以下命令，使用包含检查功能的镜像。

```sh
docker compose exec -T obsiwiki /wiki check
```

检查只在终端输出报告，不启动新服务、不访问外链、不修改文件。报告列出来源路径及待核对目标，包括无法解析的笔记或图片、同名歧义、小节、Notion 外链、异常笔记 YAML、重复 ID、冲突的自定义地址、孤立笔记和公开笔记未引用的图片。站点配置无法解析时先报错退出。报告可能包含未公开的文件名，请勿放进发布目录。

站点字段拼写、额外 YAML 文档、排序方式和部分无效的地址映射也会列入待核对项。未知字段不会阻断已有站点运行。

孤立笔记和未引用的图片仅供核对，可能仍有目录导航、草稿或其他应用在使用。复杂标题和插件语法可能需要人工确认。检查范围为库内 Markdown 和本站支持的图片，不验证公网链接可达性。

## 常用功能

- **查找笔记**　按 Ctrl+K 或 Cmd+K 搜索标题、路径和正文。标题支持全拼和首字母（例如 jiatingzuwang 或 jtzw）。用 ↑ ↓ 选择，回车打开。文件夹自动生成分类页。
- **阅读笔记**　支持 `[[笔记名]]` 链接、笔记嵌入、代码高亮、数学公式和深色模式。
- **控制发布**　在笔记顶部的 YAML 属性中设置 `draft: true` 可隐藏草稿，设置 `slug` 可自定义网址。
- **自定义顶栏**　在笔记目录的 `.obsiwiki.yaml` 中修改站名，添加直达链接或下拉菜单。保存后自动生效。

```yaml
banner:
  title: 我的知识库
  items:
    - label: Obsidian
      url: https://obsidian.md/
    - label: 快捷链接
      links:
        - name: 写作
          url: /wiki/writing
        - name: 实践
          url: /wiki/practice
```

示例中的站内路径对应[示例库](example/.obsiwiki.yaml)，使用时请换成自己的页面地址。

[MIT 许可](LICENSE) · [第三方资源](licenses/NOTICE.md) · [更新记录](CHANGELOG.md)
