# ObsiWiki Docker 部署与更新

镜像仓库为 [chirophy/obsiwiki](https://hub.docker.com/r/chirophy/obsiwiki)，支持 Linux AMD64 和 ARM64。首次正式发布成功后才有对应标签。固定版本适合生产部署，`latest` 跟随最近一次成功推送。下文的 1.1.0 仅为示例。

## 首次部署

以下命令适用于已安装 Docker Engine 和 Compose v2 或更高版本的 Debian 主机。在有权限的账户下操作。新建独立部署目录，已有部署请直接看更新章节，避免覆盖配置。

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

也可以将发行包中的 [compose.hub.yaml](compose.hub.yaml) 复制到部署目录并重命名为 `compose.yaml`。源码根目录的同名 `compose.yaml` 用于本地构建，保留原样。

把准备发布的 Markdown、附件和可选的 `.obsiwiki.yaml` 放在 vault 中，或将 WIKI_PATH 改为服务器已有发布目录的绝对路径。路径必须存在。容器以 65532:65532 运行，需要目录遍历和文件读取权限。镜像仅含程序和内嵌前端，笔记目录只读挂载到 /vault。

```sh
docker compose config --quiet
docker compose pull
docker compose up -d
docker compose ps
curl --retry 5 --retry-all-errors -fsS http://127.0.0.1:8138/api/version
docker compose exec -T obsiwiki /wiki check
```

修改端口后同步调整检查地址。版本接口返回索引版本，镜像标签请用 `docker compose images` 查看。笔记和站点配置保存后自动刷新，无需重建镜像。检查报告可能含文件名，请勿公开。

默认仅监听本机。服务没有内置登录，已索引的图片可能被直接访问。对外提供服务前请配置反向代理和访问控制，挂载目录只放允许读者访问的内容。

## 更新与回退

升级前备份笔记目录、.env 和 compose.yaml，记录当前可用的固定版本。使用 latest 时也可记录当前镜像摘要。

```sh
cd /opt/obsiwiki
docker image inspect "$(docker compose images -q obsiwiki)" --format '{{json .RepoDigests}}'
```

使用固定版本时，先将 .env 的 WIKI_VERSION 修改为已发布的目标版本号（如 1.1.0，不带 v）。跟随 latest 时保留原值。每次更新执行以下命令，拉取成功后才重建服务。

```sh
cd /opt/obsiwiki
docker compose config --quiet && docker compose pull && docker compose up -d
docker compose ps
docker compose logs --tail=50 obsiwiki
curl --retry 5 --retry-all-errors -fsS http://127.0.0.1:8138/api/version
```

回退时将 WIKI_VERSION 改为原固定版本，再执行同一组命令。若仅记录了摘要，把 compose.yaml 的 image 改为记录的完整 `chirophy/obsiwiki@sha256:…` 后执行更新。恢复跟随标签时还原 image 行。保留原挂载目录和其他环境变量。停止服务可用 `docker compose down`。

## 维护者发布流程

1. 在 Docker Hub 创建公开仓库 `chirophy/obsiwiki`，创建具有读取和写入权限的访问令牌。在 [GitHub Actions 仓库密钥](https://github.com/chirophy/ObsiWiki/settings/secrets/actions) 中设置 `DOCKERHUB_USERNAME`（chirophy）和 `DOCKERHUB_TOKEN`（令牌）。令牌只放在密钥设置中。
2. 确认仓库已启用 Actions。更新 package.json、package-lock.json、源码 compose.yaml 的版本及更新记录，运行 `python scripts/release.py --check`。将这些更改和工作流提交到发布所用的提交。
3. 在 [GitHub Releases](https://github.com/chirophy/ObsiWiki/releases/new) 创建新标签并发布正式版，例如 package.json 为 1.1.0 时使用 v1.1.0 或 1.1.0。工作流监听 [release.published](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#release)，跳过预发布版。普通提交、仅推送标签、保存草稿及编辑旧 Release 均不会发布镜像。请直接发布正式版。
4. 在 [Actions](https://github.com/chirophy/ObsiWiki/actions/workflows/docker-publish.yml) 查看测试和推送结果。工作流按发布提交构建，使用 [Buildx 交叉编译](https://docs.docker.com/build/building/multi-platform/#cross-compilation) 生成两种架构。版本标签和 latest 必须指向同一镜像索引。等本次完成后再发布下一版。重跑旧版也会更新 latest，避免重跑已被新版取代的任务。

### 手动发布当前版本

打开 [Publish Docker image](https://github.com/chirophy/ObsiWiki/actions/workflows/docker-publish.yml)，点击 **Run workflow**，选择 `main`，输入该分支 package.json 中的版本号（如 `1.0.0`），再点击 **Run workflow**。其他分支会跳过发布，版本不匹配会在登录前失败。

手动运行会构建所选 main 提交，输入的版本号只用于核对，不会检出历史标签。它与正式发布共用测试、登录、推送及校验步骤，会同时覆盖同版本镜像和 latest，不会创建 GitHub Release。完成后在运行摘要核对两个标签的 Digest。

可在发布后核对两个标签的 Digest 和 Linux 平台列表。

```sh
docker buildx imagetools inspect chirophy/obsiwiki:1.1.0
docker buildx imagetools inspect chirophy/obsiwiki:latest
```

构建上下文限定为源码仓库根目录，.dockerignore 按允许清单过滤。禁止把笔记、凭据或备份放入 web 和 public。发行工作流不上传本机文件，也不自动重启已部署的服务器。
