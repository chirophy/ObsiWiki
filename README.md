# ObsiWiki

[![GitHub Release](https://img.shields.io/github/v/release/chirophy/ObsiWiki?label=Release)](https://github.com/chirophy/ObsiWiki/releases/latest)
[![Docker Hub pulls](https://img.shields.io/docker/pulls/chirophy/obsiwiki?label=Docker%20pulls)](https://hub.docker.com/r/chirophy/obsiwiki)
[![Docker image version](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fhub.docker.com%2Fv2%2Fnamespaces%2Fchirophy%2Frepositories%2Fobsiwiki%2Ftags%2F%3Fname%3D.%26page_size%3D1&query=%24.results%5B0%5D.name&label=Image&color=2496ED)](https://hub.docker.com/r/chirophy/obsiwiki/tags)
[![GitHub Actions build](https://github.com/chirophy/ObsiWiki/actions/workflows/docker-publish.yml/badge.svg)](https://github.com/chirophy/ObsiWiki/actions/workflows/docker-publish.yml)

把 Obsidian 笔记目录变成可搜索的知识库。继续用 Obsidian 写 Markdown，保存后网页自动刷新，无需数据库。

参阅[完整配置参考](CONFIG.md)，了解站点 YAML、笔记属性、地址优先级、旧链接兼容和升级步骤。

## 快速开始

### Docker Compose

[Docker Hub 镜像](https://hub.docker.com/r/chirophy/obsiwiki/tags) 支持 Linux AMD64 和 ARM64。把要发布的笔记和图片放进 `vault`，在它的上一级目录新建 `compose.yaml`，粘贴以下内容。

```yaml
services:
  obsiwiki:
    image: chirophy/obsiwiki:latest
    ports:
      - "127.0.0.1:8138:8138"
    volumes:
      - ./vault:/vault:ro
    read_only: true
    restart: unless-stopped
```

在 `compose.yaml` 所在目录启动服务，打开 [http://127.0.0.1:8138](http://127.0.0.1:8138)。

```sh
docker compose up -d
```

**更新镜像**时在同一目录执行以下命令。要固定版本，可将 `latest` 改为 `1.0.0`。

```sh
docker compose pull && docker compose up -d
```

### Docker 命令行

也可以在包含 `vault` 的目录直接运行以下命令。两种方式任选一种。

```sh
docker run -d --name obsiwiki --restart unless-stopped \
  -p 127.0.0.1:8138:8138 \
  -v "$PWD/vault:/vault:ro" --read-only \
  chirophy/obsiwiki:latest
```

更新时先拉取镜像并移除旧容器，再重新执行上面的 `docker run` 命令。宿主机上的笔记和附件会保留。

```sh
docker pull chirophy/obsiwiki:latest && docker rm -f obsiwiki
```

已有笔记库可将 `./vault` 或 `$PWD/vault` 换成绝对路径。容器用户 `65532:65532` 需要目录遍历和文件读取权限。修改笔记后自动刷新，无需重建镜像。更多配置和回退步骤见 [Docker 部署与更新](DOCKER.md)。

> ObsiWiki 没有内置登录。默认仅监听本机，请只挂载准备公开的内容，对外提供服务前请配置访问控制。

### Windows x64

从 [GitHub Releases](https://github.com/chirophy/ObsiWiki/releases/latest) 下载文件名以 `windows-amd64.zip` 结尾的压缩包，双击 `ObsiWiki.exe` 即可试用。按 Ctrl+C 停止服务。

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

### 从源码构建（可选）

在源码根目录执行 `docker compose up -d --build`，默认加载 `example` 中的 5 篇示例笔记。可按 `.env.example` 设置 `WIKI_PATH` 和 `WIKI_PORT`。

### 本地图片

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
