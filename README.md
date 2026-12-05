# huzf 面板

一款个人定制的 Xray-core Web 管理面板。本仓库提供面板源码、安装程序、Docker 构建文件及版本发布清单。界面与 Linux 管理命令的产品名称为 **huzf**。

> **适用范围：**这是个人定制项目，不代表上游项目或其他服务的官方版本。部署前请评估服务器、网络、TLS、账号凭证和数据备份风险，并遵守所在地法律法规与服务条款。
>
> **首次登录注意：**Linux 安装脚本会在安装时配置随机管理凭证、访问端口和 Web 路径，并输出访问信息。Windows ZIP 内的 `windows_files/readme.txt` 目前列有 `admin` / `admin` 默认凭证；Windows 首次启动后必须立即修改默认密码，并检查监听地址、防火墙与 TLS，切勿使用默认凭证暴露公网。

## 目录

- [项目与仓库](#项目与仓库)
- [版本说明](#版本说明)
- [系统要求](#系统要求)
- [安装方式](#安装方式)
- [Docker 部署](#docker-部署)
- [面板与内核更新](#面板与内核更新)
- [从源码构建](#从源码构建)
- [开发与测试](#开发与测试)
- [发布流程](#发布流程)
- [相关文档](#相关文档)
- [许可与免责声明](#许可与免责声明)

## 项目与仓库

| 内容 | 仓库 | 用途 |
|---|---|---|
| 面板源码与安装包 | [Mr-huzhifei/huzf-vpn](https://github.com/Mr-huzhifei/huzf-vpn) | 本仓库；面板源码、安装程序与面板版本发布 |
| Xray 内核资产 | [Mr-huzhifei/huzf-Xray](https://github.com/Mr-huzhifei/huzf-Xray) | 面板使用的 Xray 版本清单和预编译内核文件 |
| Xray 上游项目 | [XTLS/Xray-core](https://github.com/XTLS/Xray-core) | Xray-core 上游源码与官方发布 |
| 上游面板项目 | [MHSanaei/3x-ui](https://github.com/MHSanaei/3x-ui) | 本定制项目使用的上游面板代码基础；具体版权和许可见仓库文件 |

面板源码与 Xray 内核分别发布、分别更新。安装或更新面板不会因此自动把已有 Xray 内核切换到另一个版本；内核更新通过面板的 Xray 管理流程读取独立清单处理。

## 版本说明

- 当前面板版本：**`v1.0.0`**。
- 面板版本按语义化版本管理。发布 tag 采用 `v主版本.次版本.修订版本` 格式，例如 `v1.0.0`。
- 当前面板 Release：[查看 `v1.0.0` 及安装包](https://github.com/Mr-huzhifei/huzf-vpn/releases/tag/v1.0.0)。
- 当前 Xray 版本清单：[查看 `xray-version-list.json`](./xray-version-list.json)。内核版本号与面板版本号互相独立。

请以 Release 资产、版本清单和对应 tag 为准；`main` 分支的日常提交不等于已发布、已测试的安装包。

## 系统要求

### Linux 安装

仓库安装脚本面向需要 root 权限的 Linux 主机，并根据发行版使用对应包管理器安装依赖。脚本会检查 CPU 架构；受支持架构以当前安装脚本的映射为准，包括常见 x86-64、ARM 和 s390x 变体。特定发行版及包管理器行为可能不同，正式部署前应在目标系统评估。

安装过程需要网络访问 GitHub、上游依赖下载地址以及证书申请服务。申请 Let's Encrypt 证书时需要正确配置域名或 IP 的可达性，并满足脚本所用 HTTP-01 挑战的网络条件；脚本会提示相关监听端口要求。

### Docker

需要 Docker Engine / Docker Desktop 与 Docker Compose。Dockerfile 使用多阶段构建，过程会编译 Go 面板、下载匹配架构的 Xray 内核及路由规则文件，因此首次构建依赖网络并需要构建资源。Compose 文件使用 `network_mode: host`，不能假设所有操作系统或 Docker Desktop 环境都与 Linux 主机网络模式行为相同。

### Windows 版本说明

Windows 安装包中的 `windows_files/readme.txt` 说明该版本没有 Linux 的 Bash 管理菜单，不包含 fail2ban，并需要面板进程持续运行。Windows 包当前文档列出的初始登录凭证为 `admin` / `admin`；首次启动后应立即修改密码，勿在公网使用默认凭证。运行细节和实际初始设置以对应 Release 包内说明为准。

### 从源码构建

当前 `go.mod` 声明 Go **1.26.2**，且项目依赖 CGO/SQLite 构建工具链。请使用与当前依赖兼容的 Go 与 C 编译器，不要将更旧 Go 版本示例视为受支持的构建环境。

## 安装方式

### 通过安装脚本安装

**安装脚本会以 root 权限运行并在系统上安装/配置软件，具有较高权限。** 下载并检查脚本、确认来源和目标主机后，再在你管理的 Linux 服务器上执行；不要在不可信机器或生产环境中未经审阅直接运行远程脚本。

```bash
# 下载到本机后先审阅 install.sh 内容，确认后再执行。
curl -fL \
  https://raw.githubusercontent.com/Mr-huzhifei/huzf-vpn/main/install.sh \
  -o install.sh
less install.sh
sudo bash install.sh
```

首次安装且检测到默认凭证时，安装器会生成随机用户名、密码和 Web 路径，提示设置或随机选择面板端口，并进入 TLS 证书配置流程；安装摘要会在终端显示初始访问信息。**立即通过私密渠道保存凭证与访问地址**，不要把完整终端输出、密码、证书私钥或访问路径发布到 issue、聊天记录或公共日志。若脚本检测到既有安装，则可能走不同分支；执行前先备份并阅读屏幕提示。

脚本会检查并可能创建服务、配置证书和安装所需组件。运行前确认：

1. 你已备份原有数据库、配置与证书。
2. 你理解脚本需要的 root 权限与它对 systemd / 网络监听端口的修改。
3. 域名 DNS、主机防火墙和云安全组已按预期配置。
4. 当前执行环境与脚本支持的 Linux 发行版、CPU 架构相符。

版本化安装与升级请先查看 [GitHub Releases](https://github.com/Mr-huzhifei/huzf-vpn/releases) 和 [发布流程](docs/release-process.md)，不要把 `main` 分支上的安装脚本当作固定版本快照。

## Docker 部署

仓库提供 `docker-compose.yml` 与多阶段 `Dockerfile`。Compose 使用主机网络模式，并将数据库目录和证书目录挂载到容器；在 Linux 主机上运行时请理解这会使容器共享宿主机网络命名空间。

```bash
git clone https://github.com/Mr-huzhifei/huzf-vpn.git
cd huzf-vpn

docker compose build
docker compose up -d
docker compose ps
docker compose logs --tail=100 huzf
```

默认 Compose 服务名为 `huzf`，容器名为 `huzf_app`。更新镜像需重新构建：

```bash
git pull
docker compose build --no-cache
docker compose up -d
```

### Docker 数据目录

当前 Compose 将：

- 宿主机 `./db/` 挂载到容器 `/etc/x-ui/`，持久化数据库与面板数据；
- 宿主机 `./cert/` 挂载到容器 `/root/cert/`，供证书相关配置使用。

**不要删除这些目录来排查问题。** 更新镜像或重建容器前先备份。相对路径以 Compose 项目目录为基准；在 Linux 主机上可先检查目录是否存在和权限是否符合需要：

```bash
mkdir -p db cert
```

### 网络与端口

Compose 使用 `network_mode: host`，没有声明普通的 `ports:` 端口映射。应用监听端口来自面板配置，源码默认 Web 端口为 **2053**，但安装器可修改端口，实际访问地址以当前面板设置及启动日志为准。订阅端口默认配置为 **2096**；是否监听还受面板设置与网络环境影响。

由于 host 网络会直接使用主机网络接口，不能把容器隔离或未声明 `ports` 理解成服务不可从外部访问。请检查应用监听地址、主机防火墙、云安全组和 TLS 配置，关闭不需要的端口，并使用可信 HTTPS 配置保护管理界面。

> Docker Compose 使用 host 网络的行为依 Docker Engine、Linux 与 Docker Desktop 平台而异。当前仓库配置面向 host 网络语义；如果在 Docker Desktop 上启动失败或端口行为不同，应先验证该平台对 host 网络模式的支持，不要假定修改 `ports` 即可等价替换。

### 检查容器

```bash
docker compose ps
docker compose logs --tail=100 huzf
```

日志可能包含服务状态、访问信息或敏感配置；公开前先脱敏。容器健康状态正常并不代表管理端已安全暴露，部署后仍需核对 TLS、账号口令与监听范围。

## 面板与内核更新

### 面板更新

面板更新使用 **huzf-vpn** 仓库的面板 Release 和面板版本清单。手动升级前应：

1. 核对目标 Release tag 和目标平台资产。
2. 备份数据库、证书、面板配置与自定义服务文件。
3. 阅读对应版本的变更记录和升级说明。
4. 升级后确认面板服务、登录入口、节点配置与订阅链接正常。

常见 Linux 管理入口可以运行：

```bash
huzf
huzf status
huzf start
huzf stop
huzf restart
```

具体支持的命令和参数以当前安装版本的 `huzf` 管理脚本为准。修改运行中的配置前，先确认命令作用对象与数据路径；不要对陌生服务直接批量停止或删除。

### Xray 内核更新

面板从 [huzf-Xray 的 `xray-version-list.json`](https://github.com/Mr-huzhifei/huzf-Xray/blob/main/xray-version-list.json) 获取内核版本和各平台资产 URL。切换内核会替换 Xray 可执行文件、更新其版本标记并重启 Xray 服务；它不同于更新面板程序。

- 面板安装时若 `/usr/local/huzf/bin/xray` 已存在，安装脚本会保留现有内核，不自动替换。
- 手动从清单选择内核时，请先确认版本 tag、平台架构与 Release 资产匹配。
- 升级前保存当前内核、相关配置和服务状态，以便必要时恢复。

## 从源码构建

需要 Go 1.26.2 或当前依赖要求的兼容版本，并准备 CGO 编译工具链。Dockerfile 安装 `build-base`、GCC 等构建依赖；Go 模块中包含 SQLite CGO 驱动。

```bash
go test ./...
go build -o huzf main.go
```

在 Windows 等平台构建时，应根据目标环境使用适配的 CGO 编译器。上面的本机命令不会自动生成官方 Release 的多平台安装归档，也不会生成或下载所有运行时路由数据库文件。

## 开发与测试

本仓库主要为 Go 项目，CI 在 push、tag 与 Pull Request 上执行代码格式、静态分析和测试检查；正式面板 Release 由 `vX.Y.Z` tag 触发。提交前建议运行：

```bash
gofmt -l .
go vet ./...
go test ./...
git diff --check
```

如 `gofmt -l .` 输出了文件名，先格式化并复查差异。CI 使用 race detector 与随机测试顺序，推荐本地也执行：

```bash
go test -race -shuffle=on ./...
```

## 发布流程

面板与 Xray 内核是两条独立的发布链路；两个仓库出现相同的 `v1.0.0` 不表示它们共享发布编号或发布日期。

### 面板发布（本仓库）

1. 阅读 [`docs/release-process.md`](./docs/release-process.md) 与当前 [`CHANGELOG.md`](./CHANGELOG.md)。
2. 将根目录 `VERSION` 与 `config/version` 设置为相同的纯版本号，例如 `1.0.1`。
3. 更新 `version.json`：版本字段必须与发布 tag 一致，下载 URL 必须指向对应 tag 的真实 Release 资产。
4. 运行测试、格式检查和安装脚本语法检查；复核数据备份/升级兼容说明。
5. 将源码合并到 `main`，再创建并推送匹配的 `vX.Y.Z` tag。CI 先验证代码，再构建并上传对应平台的归档。
6. 打开 GitHub Release 核对资产名称、版本清单、各平台包和下载链接。

普通 `main` 提交会运行分析/测试，但不会生成面板二进制 Release；Docker workflow 的手动运行和 tag 触发行为请以 `.github/workflows/docker.yml` 当前配置为准。

### Xray 内核发布

内核发布应在独立的 [`huzf-Xray`](https://github.com/Mr-huzhifei/huzf-Xray) 仓库操作，更新内核清单并推送该仓库对应的版本 tag。面板仓库中的 `xray-version-list.json` 是构建和安装时携带的清单副本；面板运行时读取的地址和更新行为以源码实现为准。详细步骤见 [发布流程](docs/release-process.md)。

## 相关文档

- [中文快速介绍](README.zh_CN.md)
- [变更记录](CHANGELOG.md)
- [贡献指南](CONTRIBUTING.md)
- [详细发布流程](docs/release-process.md)
- [GNU GPL v3 许可证](LICENSE)

## 许可与免责声明

本仓库保留上游及第三方项目的版权和许可证要求，具体授权范围以 [`LICENSE`](./LICENSE)、文件头声明及相关上游项目的许可证为准。**不要把上游许可自动推定为对所有界面素材、构建产物或第三方规则数据的统一授权。**

本项目按“现状”提供，不承诺持续可用、符合特定用途或无安全缺陷。部署者需自行管理登录口令、数据库、订阅链接、TLS 私钥、服务器防火墙与备份，并确认使用符合所在地法律法规和相关服务条款。
