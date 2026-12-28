# ObsiWiki 配置参考

站点配置文件为笔记目录根部的 `.obsiwiki.yaml`。可以省略，旧版单菜单也可以继续使用。以下示例使用示例库里的文件名，复制到自己的库时请替换路径。

## 站点配置

```yaml
sort: date_desc
nav:
  - 开始阅读.md
  - 写作
  - 实践
home:
  title: 我的知识库
  subtitle: 记录与分享
  recent:
    enabled: true
    limit: 5
  icons:
    写作: pen-line
    实践: layers
banner:
  title: 我的笔记
  items:
    - label: 写作
      url: /wiki/writing
    - label: 快捷链接
      links:
        - name: 开始阅读
          url: /wiki/getting-started
        - name: Obsidian
          url: https://obsidian.md/
routing:
  mode: original
  lowercase: true
  separator: "-"
  redirect: true
images:
  trusted_hosts:
    - img.example.com
folders:
  写作: writing
  实践: practice
routes:
  开始阅读.md: getting-started
aliases:
  old/start: 开始阅读.md
```

使用 UTF-8、空格缩进和单个 YAML 文档。路径从笔记目录根部开始，用 `/` 分隔。Linux 文件名区分大小写。文件路径保留 `.md`，地址映射中的地址不带 `/wiki/`。含井号、冒号、纯数字等容易被 YAML 解释的字符串建议加引号。

| 字段 | 默认值与行为 |
| --- | --- |
| `sort` | 默认 `date_desc`。支持 `date_asc` 和 `name`。名称排序依据文件名，日期排序时有日期的笔记在前。 |
| `nav` | 完整路径列表。在每一级优先排列列出的项目，未列出的项目仍会显示。同级文件再按 `order`、日期或名称排序。 |
| `home.title`、`home.subtitle` | 首页标题默认使用站名。副标题可用空字符串隐藏。 |
| `home.recent` | 默认显示最近 5 篇。设 `enabled: false` 隐藏，正整数 `limit` 控制数量。 |
| `home.icons` | 一级目录名映射到图标。可选 monitor、network、container、hard-drive、code、bookmark、pen-line、layers，其他值回退到文件夹。 |
| `banner.title` | 非空时优先于环境变量 `SITE_TITLE`。 |
| `banner.items` | 列表项使用 `label` 和 `url` 或 `links`，两者都有时直达地址优先。菜单子项用 `name`、`url`。站内地址以单个斜杠开始，外链使用 HTTP 或 HTTPS。 |
| `routing.mode` | 默认 `original` 使用原始路径。可选 `pinyin` 转拼音、`short` 用短地址。自动地址可能随文件移动而改变。 |
| `routing.lowercase`、`routing.separator` | 拼音模式默认将英文字母转小写，分隔符仅支持 `-` 或 `_`，默认 `-`。 |
| `routing.redirect` | 默认开启规范地址跳转。关闭后旧地址仍可解析。 |
| `images.trusted_hosts` | 可信外链图床 HTTPS 域名白名单（支持精确域名和 `*.example.com` 子域通配）。白名单内的 HTTPS 外链图片将直接渲染显示，无需点击加载；其他外链仍保持点击加载以保护隐私。 |
| `folders` | 目录路径 → 自定义目录地址。每段用小写英文字母、数字和单连字符，各段用斜杠分隔。 |
| `routes` | 文件路径 → 完整自定义地址，优先于笔记的 `slug`。 |
| `aliases` | 旧地址 → 当前文件路径。不能覆盖已有笔记或目录地址，迁移后请验证旧书签。 |

旧版允许直接在 `banner` 下放置 `label` 和 `links` 或 `url`。若配置了 `items` 列表，前端优先读取该列表。

## 单篇笔记属性

```markdown
---
title: 家庭组网
date: "2026-01-02"
updated: "2026-02-01"
order: 10
slug: practice/home-network
id: home-network
draft: false
---
正文
```

- `title` 可省略。默认先取正文开头的一级标题，再取文件名。支持保留其他 Obsidian 自定义属性。
- `date` 支持 `YYYY-MM-DD`、`YYYY/MM/DD`，可附加空格和时分，也支持 RFC3339。兼容 `时间` 字段。最近更新优先采用 `updated`，其次是日期，最后为文件修改时间。
- `order` 为整数，较小值在前。显式排序优先于日期。
- 子目录笔记的单段 `slug` 追加到目录地址后，多段 `slug` 使用完整地址。避免重复地址。
- `id` 是可选的永久标识。用 1 至 64 位英文字母、数字、下划线或连字符，以字母或数字开头。唯一且无冲突时生成 `/wiki/p/<id>`。移动文件时保留原 ID。
- `draft: true` 或 `publish: false` 隐藏该笔记。独立图片仍可能通过地址访问。隐藏目录、点开头的文件和符号链接不参与正常索引。

## 检查和升级

1. 备份笔记、附件、站点配置、环境变量文件及原程序。升级时保留原库和挂载，不要用示例库覆盖。
2. 用新程序在副本执行 `ObsiWiki.exe check`，或在新容器内执行 `/wiki check`。阅读终端报告。命令成功退出表示检查完成，可能仍有待核对项。
3. 保存笔记或站点配置后，服务约每 2 秒扫描一次，网页约每 2 秒检查索引版本。首次启动时站点 YAML 解析失败或路由模式、分隔符不合法会停止启动。运行中扫描失败会保留上一次有效索引，修正后自动重试。单篇笔记的 YAML 无效则该篇不会发布。未知站点字段会被忽略，可用 `check` 查找拼写错误。
4. 复查首页、搜索、旧地址、双链和图片。更换环境变量或程序后需重启服务。若升级异常，恢复原程序与匹配的配置。

`assign-ids` 默认只预览。只有带 `--write` 才会改写笔记。操作前另做备份并暂停同步，默认只读容器不适合写入。

## 环境变量

原生程序读取 `VAULT_DIR`（默认相对工作目录的 `example`）、`HOST`（默认 `127.0.0.1`）、`PORT`（默认 `8138`）、`SITE_TITLE`（默认 `ObsiWiki`）。管理脚本通过 `-Vault` 和 `-Port` 指定目录及端口。

Compose 在项目目录读取 `.env` 的 `WIKI_PATH`、`WIKI_PORT` 和 `SITE_TITLE`。默认把 `./example` 只读挂载到容器内的 `/vault`，宿主机只绑定 `127.0.0.1:8138`。修改后运行 `docker compose up -d --build`。站点没有内置登录，请只挂载可发布的内容。
