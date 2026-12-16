# ObsiWiki

用 Obsidian 写 Markdown，直接从文件夹发布知识库。Go 服务内嵌 Vue 前端，运行时无需 Node.js、数据库或外部内容服务。编辑笔记后页面自动刷新。

## 快速开始

### Windows

解压 Windows x64 发行包，双击 `ObsiWiki.exe`，访问 [本地首页](http://127.0.0.1:8138/) 或 [知识库](http://127.0.0.1:8138/wiki)。默认加载随包提供的 5 篇示例。按 Ctrl+C 停止服务。

要使用自己的内容，请将准备发布的 Markdown 和附件放在独立目录。在解压目录打开 PowerShell，按实际情况修改路径和端口。

```powershell
$env:VAULT_DIR = 'D:\WikiPublic'
$env:HOST = '127.0.0.1'
$env:PORT = '8139'
$env:SITE_TITLE = '我的知识库'
.\ObsiWiki.exe
```

在 Obsidian 中打开该笔记目录即可继续写作。服务没有内置登录，普通笔记默认可见，挂载前请检查发布范围。

### Docker Compose

在源码目录运行 `docker compose up -d --build` 试用示例库。使用自己的目录时先复制 `.env.example` 为 `.env`，修改 `WIKI_PATH`、`SITE_TITLE` 和 `WIKI_PORT`。详见下方部署说明。

## 阅读体验

站内链接通过 Vue 切换内容。新文章加载完成前保留当前正文，最近 12 篇文章缓存在当前标签页内，笔记库版本变化后自动失效。浏览器前进、后退和标题锚点均可使用。按 Ctrl 或 Cmd 点击仍可以在新标签页打开。

首页主题按钮可切换落日和星月山景，偏好保存在浏览器中。页面过渡遵循系统的减少动态效果设置。浏览器不支持视图过渡时自动使用简化的入场动画。

## 写作和发布

- 首页只展示有公开笔记的一级文件夹，按 `nav` 排序并递归统计篇数。点击「进入知识库」打开 `/wiki` 总览，根目录笔记也能在这里找到。原有 `/?note=路径.md` 和 `/wiki?note=路径.md` 仍可用。
- Frontmatter 可设 title、slug、整数 order、draft: true 或 publish: false。隐藏文件、符号链接及无效的 YAML 头会跳过。
- HTTPS 外链图片需点击后才会向对应图床请求。图片过期或被图床拒绝时，请改为引用本地图片。
- 支持短链接、别名、同名时指定路径、整篇嵌入（最多两层）、本地图片、提示框、公式和代码高亮。Ctrl K 或 Cmd K 搜索标题、路径和正文，空格分隔多个词。尚无反向链接面板、图谱、Mermaid 和 Dataview。
- 服务每两秒检查文件大小和修改时间，只重读有变化的 Markdown。页面每两秒检查版本。同步后通常四秒内显示。大小、时间戳都不变的替换可能被忽略。跨设备同步需另配工具。
- 默认无鉴权，只绑定本机。仅挂载可信的公开目录，所有普通 Markdown 默认发布，支持的图片即使只被草稿引用也可直接访问。勿挂载私人笔记库。公网发布前请另配反向代理、HTTPS 和访问控制。

## 顶栏名称与快捷链接

在笔记库根目录的 `.obsiwiki.yaml` 中编辑 `banner`，保存后页面自动刷新。以下四个示例任选一个。文件中已有 `banner` 时，直接修改这一段，保留其他配置。也可以参考[随包示例](example/.obsiwiki.yaml)。

### 单个直达链接

用 `label` 设置「知识库」右侧的文字，用 `url` 设置点击后打开的地址。下例点击「写作」直接进入示例库的写作分类。

```yaml
banner:
  title: 我的笔记
  label: 写作
  url: /wiki/writing
```

### 多个并排的直达链接

使用 `items` 列表，每个入口以 `- label` 开头，下一行的 `url` 与 `label` 对齐。下例在宽屏上依次显示「首页」「知识库」「Obsidian」「GitHub」，点击后两个入口可分别打开对应网站。

```yaml
banner:
  items:
    - label: Obsidian
      url: https://obsidian.md/
    - label: GitHub
      url: https://github.com/
```

### 单个下拉菜单

原有的 `label + links` 写法可以继续使用。顶栏显示「快捷链接」，展开后能看到「写作」和「实践」。菜单内每个链接的名称用 `name` 指定。

```yaml
banner:
  label: 快捷链接
  links:
    - name: 写作
      url: /wiki/writing
    - name: 实践
      url: /wiki/practice
```

### 直达链接和下拉菜单混排

在同一份 `items` 列表中，直达入口使用 `url`，下拉菜单使用 `links`。下例的「写作」「实践」可直接打开，「常用网站」可展开。

```yaml
banner:
  items:
    - label: 写作
      url: /wiki/writing
    - label: 实践
      url: /wiki/practice
    - label: 常用网站
      links:
        - name: Obsidian
          url: https://obsidian.md/
        - name: GitHub
          url: https://github.com/
```

### 改名与显示规则

- **修改站名**。在任一示例的 `banner:` 下一行添加两个空格缩进的 `title: 我的笔记`。左上角和浏览器标题会使用这个名称。留空时沿用 `SITE_TITLE`。首页大标题默认跟随站名，也可用 `home.title` 单独设置。
- **填写地址**。以单个 `/` 开头的站内路径在当前页打开。换库时将示例路径替换为目标页面网址中从 `/wiki` 开始的部分。完整 HTTP 或 HTTPS 地址在新标签页打开。链接会公开显示，请勿填写带有密钥的地址。
- **避免重复键**。在同一层重复写 `label` 或 `links` 会导致 YAML 解析失败。添加第二个入口时，把原入口和新入口都放进 `items`。配置了列表时优先使用列表，同一项同时写了 `url` 和 `links` 时优先使用非空的 `url`。
- **屏幕宽度**。宽屏超过三个入口时，前两个保留，其余收进「更多」。窗口宽度不超过 900 像素时，多个入口合并到链接图标下。只有一个直达链接时仍可直接点击。无有效链接时隐藏入口。

## 首页与分类概览

文件夹自动生成概览。点击卡片、侧栏文件夹名或面包屑可进入对应层级，点击侧栏箭头可单独展开或收起。示例库的写作分类使用 `/wiki/writing`。旧链接 `/wiki?folder=写作` 自动跳转到英文网址。

在笔记库根目录的 `.obsiwiki.yaml` 中可选填以下设置。已有 `home` 时直接修改其中的字段。保存后自动刷新，无需构建。

```yaml
home:
  title: ObsiWiki
  subtitle: 在这里，翻阅笔记，串联知识。
  recent:
    enabled: true
    limit: 5
  icons:
    写作: pen-line
    实践: layers
```

- `title` 只改首页大标题，默认沿用站名。图标按完整文件夹相对路径配置，支持 `monitor`、`network`、`container`、`hard-drive`、`code`、`bookmark`、`pen-line` 和 `layers`。其他值使用默认文件夹图标。
- 最近更新默认显示 5 篇，改成 `limit: 3` 可显示 3 篇，`enabled: false` 可关闭。排序按每篇笔记首个有效的 `updated`、`date`、`时间` 或文件修改时间从新到旧，独立于侧栏顺序。列表日期按 UTC 展示。
- 有创建日期的旧文修改正文时，记得同步更新 `updated`。仅依赖文件修改时间时，复制或同步可能影响排名。

## 表情短码

在正文或表格中输入 `:smile:` 即可显示 😄。要保留原始短码供复制，用一对反引号包住它。代码块、未知短码和普通标点保持原样。

普通表情由本机字体绘制。15 个 GitHub 专属表情（如 `:bowtie:`、`:octocat:`、`:shipit:`）使用来自 [GitHub 官方表情清单](https://api.github.com/emojis) 的 PNG 图标，随应用打包在 `public/assets/emoji-v1/`，阅读时无需联网。旧短码 `:squirrel:` 使用 🐿️。

浏览器标签页图标沿用页头点阵标志，支持系统深浅色。替换 `public/assets/obsiwiki-v1.svg` 时请同步修改文件名及 `index.html` 中的引用，以免浏览器沿用长期缓存。

## 文章字段速查

所有字段均可选。把 YAML 元数据（Frontmatter）放在 Markdown 文件最开头，第一行和结束行各写一个 `---`。如果已有元数据，直接在原来的两条分隔线之间补充字段。字段名区分大小写，冒号后留一个空格。

```yaml
---
title: Docker 基本操作
slug: docker
order: 10
date: 2025/01/20
updated: 2025-02-12
draft: false
publish: true
---
```

| 字段 | 类型与示例 | 用途和省略时的行为 |
| --- | --- | --- |
| `title` | 文本，如 `Docker 基本操作` | 页面标题和侧栏名称。未填写时先取正文首行的 `# 一级标题`，再取不含扩展名的文件名。 |
| `slug` | 文本，如 `docker` | 单段名称跟随目录，完整路径固定网址。留空时按 routing.mode 自动生成。 |
| `id` | 文本，如 `"a8f32c91de"` | 可选的永久链接标识。1 至 64 个英文字母、数字、短横线或下划线，首字符为字母或数字，区分大小写。 |
| `order` | 整数，如 `10` | 同级笔记中，写了该字段的优先，数值越小越靠前。支持负数，`0` 也算手动指定。建议用 10、20、30，方便后续插入。 |
| `updated` | 日期或时间，如 `2025-02-12` | 首页最近更新与概览列表的展示日期，保留原有侧栏排序。 |
| `date` | 日期或时间，如 `2025/01/20 09:30` | 默认从新到旧排序。未填写时读取 `时间`，侧栏排序不使用文件修改时间。 |
| `时间` | 日期或时间，如 `2025-01-20` | 兼容旧笔记的日期字段。`date` 非空时优先使用 `date`，无需同时填写。 |
| `draft` | 布尔值，默认 `false` | 设为 `true` 时视为草稿，不进入文章列表、搜索和正文接口。 |
| `publish` | 布尔值，默认 `true` | 设为 `false` 时隐藏该文章。即使写了 `publish: true`，也不会发布 `draft: true` 的草稿。 |

日期支持 `YYYY/MM/DD`、`YYYY-MM-DD`、以上两种格式加空格和 `HH:mm`，以及 RFC3339。布尔值直接写 `true` 或 `false`，不要加引号。当前侧栏按实际文件夹分组，`category` 和 `tags` 不参与分组或排序。

### 标题附近的横线

- **文件开头**的两行 `---` 包住元数据。程序读取字段后会移除整个元数据块，这两行不会显示在页面上。
- **主题样式**从 0.3.1 起使用字号、字重和留白区分标题层级，标题不自动添加横线。
- **正文分隔线**可以用单独一行 `---` 表示，建议前后各空一行。每条分隔线显示为一条随明暗主题变化的灰色细线。
- 普通文字下一行直接写 `---`，中间不空行时，Markdown 通常会把上一行识别为二级标题（Setext 写法）。

## 固定网址与导航顺序

### 自动路由和手动覆盖

直接挂载 Markdown 文件夹即可使用。默认保留文件夹名和文件名，包括中文、空格和大小写，仅去掉末尾的 `.md`。同名文章和目录同时存在时，文章使用原路径，目录使用 `/wiki?folder=目录`。浏览器复制网址时可能会自动编码中文和特殊字符。服务只在内存中生成路由，默认不修改文件。以下设置都可省略，在笔记库根目录的 `.obsiwiki.yaml` 中按需添加。

```yaml
routing:
  mode: original
  lowercase: true
  separator: "-"
  redirect: true
```

| 模式 | 没有手动设置的文章 | 没有手动设置的目录 |
| --- | --- | --- |
| `original`（默认） | `技术笔记/Linux 基础/安装教程.md` → `/wiki/技术笔记/Linux 基础/安装教程` | `/wiki/技术笔记/Linux 基础` |
| `pinyin` | `技术笔记/Linux基础/Docker安装教程.md` → `/wiki/ji-shu-bi-ji/linux-ji-chu/docker-an-zhuang-jiao-cheng` | 逐层生成拼音，继承已配置的上级目录路径 |
| `short` | `/wiki/p/<id>`，没有有效 ID 时使用文件相对路径的 12 位哈希 | `/wiki/f/<12 位哈希>` |

- **优先顺序**为 `routes`、完整 `slug`、所在目录加单段 `slug`、自动生成。已配置的 `folders` 优先于自动目录名。手动配置不做大小写和分词转换。要完全锁定文章网址，请写完整 slug。
- `lowercase: false` 保留自动拼音模式中的英文大小写。`separator` 支持 `-`、`_`。汉字按单字读音转写，ü 写作 v，多音字可手动修正。符号和空格用作分隔，无法生成文字的名称使用哈希。
- 拼音模式下，同音等冲突按文件路径顺序分配，后续冲突项加哈希后缀。自动地址依赖文件路径和冲突情况，移动文件、切换模式或新增同名文件后可能改变。原始文件路径保留给对应笔记。
- `redirect: true` 默认把原始地址、兼容别名、永久链接和旧查询参数跳转到当前主地址。设为 `false` 时保留访问地址，仍显示相同内容。历史自定义地址请手动登记到 `aliases`。

0.6.0 用户如需继续使用原来的自动拼音地址，请显式设置 `routing.mode` 为 `pinyin`。示例库已有手动英文映射和 slug，继续使用英文地址。

### 永久链接和可选的批量 ID

给文章添加唯一的 `id`（例如 `id: "a8f32c91de"`），在文章面包屑旁即可使用「复制永久链接」。浏览器限制剪贴板时可以手动复制。示例永久地址为 `/wiki/p/a8f32c91de`，文件移动或更换 slug 后仍可使用。ID 是公开标识，不能用于访问控制。重复、无效或与现有地址冲突的 ID 不启用永久链接。

可以在可写的笔记库副本上运行以下命令。先备份笔记并暂停同步，确认预览中的文件后再选择是否写入。默认 Docker 挂载为只读，请在宿主机运行写入命令。

```powershell
$env:VAULT_DIR = "D:\Notes"
.\ObsiWiki.exe assign-ids
.\ObsiWiki.exe assign-ids --write
```

第一条命令只预览，第二条为当前可发布且缺少 ID 的文章写入随机 16 位十六进制 ID。已有 ID、草稿和隐藏文件跳过。逐文件保存，遇错停止，已经写入的 ID 会保留，重复执行不覆盖。正常启动服务不会执行此命令。

### 手动指定英文网址

在笔记库根目录的 `.obsiwiki.yaml` 中维护 `folders`，左侧使用实际目录，右侧填写完整英文路径。每一级分别配置，省略 `/wiki/` 前缀。建议用小写英文、数字和短横线。

```yaml
folders:
  写作: writing
  写作/教程: writing/guides
  实践: practice
```

在 `写作/教程/排版指南.md` 顶部填写完整路径，可让移动文章后的地址保持不变。

```yaml
---
slug: writing/guides/formatting
---
```

分类地址为 `/wiki/writing/guides`，文章地址为 `/wiki/writing/guides/formatting`。若希望文章随目录配置变化，可只填 `slug: formatting`。没有设置 slug 时会自动生成。目录映射应唯一且符合小写英文路径格式，避免与文章地址冲突。改动英文网址时，请把原文章地址加入 `aliases` 以兼容书签。

### 通用规则

假设上面的笔记在 `Linux/Docker 基本操作.md`，不同写法对应以下地址。这里使用默认原始路径模式。

| 配置 | 访问地址 | 移动文件后的表现 |
| --- | --- | --- |
| 不填 `slug` | `/wiki/Linux/Docker 基本操作` | 跟随目录和文件名 |
| `slug: docker` | `/wiki/Linux/docker` | 跟随目录，重命名文件不影响网址 |
| `slug: guides/docker` | `/wiki/guides/docker` | 从知识库根指定完整路径，移动文件不影响网址 |
| `slug: /docker` | `/wiki/docker` | 固定在知识库根 |

单段 slug 在不同目录可重复。旧版省略目录的短地址在唯一且未被其他文章占用时自动跳转到新地址。仍支持原始文件路径和旧版 `?note=` 链接。完整路径不能包含 `?`、`#`、反斜杠或相对路径段。无效、重复或与其他笔记原始路径冲突时使用可用的自动路径。跨目录移动前，如需保留原网址，可把旧路径（去掉 `/wiki/` 前缀）作为多段 slug 写入该笔记。

也可以只编辑笔记库根目录的 `.obsiwiki.yaml`，不用逐篇修改 Markdown。使用正斜杠和完整文件名，目录名不加扩展名。示例中根目录先展示开始阅读，再展示 Linux 和 MacOS。Linux 下首先展示 Docker 基本操作。

```yaml
sort: date_desc
nav:
  - 开始阅读.md
  - Linux
  - MacOS
  - Linux/Docker 基本操作.md
routes:
  Linux/Docker 基本操作.md: linux/docker
```

| 配置项 | 作用 |
| --- | --- |
| `nav` | 在每一级目录中优先按清单顺序排列笔记和文件夹，优先级高于文章的 `order`。未列出的条目仍会显示。 |
| `sort` | 默认 `date_desc` 从新到旧，也可用 `date_asc` 从旧到新或 `name` 按文件名。仅用于同级、同一手动排序优先级的笔记。 |
| `routes` | 把笔记相对路径映射到相对于 `/wiki/` 的完整网址，单段值也不自动加目录。优先于文章的 `slug`。 |
| `aliases` | 旧网址到新笔记的映射。左侧去掉 `/wiki/`，右侧为笔记库内的完整相对路径，包含 `.md`。已有网址优先，目标不存在或未发布时忽略。 |

例如把 `入门/链接.md` 移入写作目录时，可在笔记库的 `.obsiwiki.yaml` 中加入以下条目。已有 aliases 段时只追加缩进的映射行。旧的文件路径、对应的 `?note=` 链接以及另行列出的旧 slug 会跳转到新网址。

```yaml
aliases:
  "入门/链接": "写作/双向链接.md"
```

同级排序依次看 `nav`、`order`、`sort`。日期排序时，缺失或解析失败的日期排在有效日期之后，同日期按文件名排列。未指定顺序的子文件夹在同级笔记之后按名称排列。配置文件不参与发布，保存后自动重读。更改当前文章的网址后，从侧栏重新进入。

## Docker Compose

在源码目录执行。默认挂载 example，使用宿主机回环地址 8138，先确认端口空闲。在项目根目录的 .env 中可设置 WIKI_PATH=/srv/obsiwiki/public-notes 和 SITE_TITLE=我的知识库。确保容器 UID 65532 可读取目录及子文件。

```sh
docker compose config --quiet
docker compose up -d --build
docker compose ps
curl -fsS http://127.0.0.1:8138/api/version
```

更新程序时重新构建，修改笔记只需同步文件。docker compose down 停止容器，保留挂载目录。Docker 镜像仅包含 Go 程序和内嵌前端，不打入笔记。

## 源码开发

使用 Go 1.27、Node.js 24（最低 22.12.0）和 npm。在源码根目录执行以下命令。

```sh
npm ci --ignore-scripts
npm test
npm run build
go test .
go build -trimpath -o ObsiWiki-dev.exe .
```

编译 Go 前需要先生成 dist。Vite 在构建时用 pinyin-pro 生成离线单字表，随程序嵌入。许可见 `/assets/pinyin-license.txt`。启动 Go 服务后，npm run dev 可使用 Vite 热更新，默认代理到本机 8138。变更程序后重新编译并重启对应进程。


## 构建发行包

另需 Python 3.12 或更高版本。从源码根目录执行。

```sh
python scripts/release.py --check
python scripts/release.py
```

默认在 `releases/v版本号/` 生成源码包和 Windows x64 包。可用 `--output` 指定输出父目录。已有同名文件时停止。脚本在独立临时目录安装依赖、运行测试和静态检查、构建程序并校验压缩包。

发布清单见 `scripts/release-files.json`。新增文件需要审阅后加入清单，示例文件的 SHA-256 按 LF 换行计算。脚本检查未登记资源、样例变化和部分常见凭据格式，发布前仍需人工审阅内容。不要将自己的笔记放进源码目录或作为发行示例。

## 许可

原创代码采用 [MIT](LICENSE) 许可。第三方资源见 [说明](licenses/NOTICE.md)。版本历史见 [CHANGELOG](CHANGELOG.md)。
