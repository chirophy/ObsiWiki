# ObsiWiki

把 Obsidian 笔记目录变成可搜索的知识库。继续用 Obsidian 写 Markdown，保存后网页自动刷新，无需数据库。

## 快速开始

从 [GitHub Releases](https://github.com/chirophy/ObsiWiki/releases/latest) 下载对应的压缩包，解压后按以下任一方式启动。默认访问 [http://127.0.0.1:8138](http://127.0.0.1:8138)，可先浏览随包提供的 5 篇示例笔记。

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

下载文件名以 `source.zip` 结尾的源码包。在解压目录将 `.env.example` 复制为 `.env`，设置笔记目录 `WIKI_PATH` 和本机端口 `WIKI_PORT`，然后运行以下命令。

```sh
docker compose up -d --build
```

执行 `docker compose down` 停止服务。笔记目录以只读方式挂载。

> ObsiWiki 没有内置登录。请只挂载准备公开的笔记和附件。公网部署时请另行配置访问控制。

### Debian 本地图片

在装有 Docker Compose 的 Debian 服务器上解压源码包，进入包含 compose.yaml 的目录。将准备发布的 Markdown 和图片一起放入服务器目录，例如 `/srv/obsiwiki/vault`。容器用户 65532 需要目录遍历和文件读取权限。在 .env 中设置以下内容，保留已有的其他配置。

```dotenv
WIKI_PATH=/srv/obsiwiki/vault
WIKI_PORT=8138
```

```sh
docker compose config --quiet
docker compose up -d --build
curl -fsS http://127.0.0.1:8138/api/version
```

默认只监听服务器本机。整个目录只读挂载到 /vault，图片无需打包或配置图床。比如库内的 `附件/设备 图.png`，可写 `![[附件/设备 图.png|640]]` 或 `![设备](/附件/设备%20图.png)`。也支持相对笔记的路径。Linux 文件名区分大小写，重名图片建议写全路径。支持 PNG、JPG/JPEG、WebP、GIF、AVIF。已索引图片即使只被草稿引用也可能公开，请将私密附件放在挂载目录外。

点击正文图片打开灯箱，用滚轮或按钮缩放，放大后拖动，双击切换缩放，按 Esc 或点击空白处关闭。外链图片需要手动加载。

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
