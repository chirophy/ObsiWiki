# 第三方资源

ObsiWiki 的 MIT 许可覆盖项目原创代码。第三方代码、图片及商标由各自权利人保留相应权利。

- 离线拼音表由 [pinyin-pro](https://github.com/zh-lx/pinyin-pro) 在构建时生成，见 [MIT 许可](pinyin-pro.txt)。
- `public/assets/emoji-v1/` 的 15 张 PNG 来自 [GitHub Emoji 清单](https://api.github.com/emojis)，对应同名短码。图片不包含在本项目的 MIT 授权范围内。
- 服务端使用 [Goldmark](https://github.com/yuin/goldmark) 提取 Markdown 链接，见 [MIT 许可](goldmark.txt)。
- 前端依赖及锁定版本列于 package-lock.json，Go 依赖列于 go.mod 和 go.sum。
