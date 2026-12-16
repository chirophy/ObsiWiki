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

### Docker Compose

下载文件名以 `source.zip` 结尾的源码包。在解压目录将 `.env.example` 复制为 `.env`，设置笔记目录 `WIKI_PATH` 和本机端口 `WIKI_PORT`，然后运行以下命令。

```sh
docker compose up -d --build
```

执行 `docker compose down` 停止服务。笔记目录以只读方式挂载。

> ObsiWiki 没有内置登录。请只挂载准备公开的笔记和附件。公网部署时请另行配置访问控制。

## 常用功能

- **查找笔记**　按 Ctrl+K 或 Cmd+K 搜索标题、路径和正文。文件夹自动生成分类页。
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
