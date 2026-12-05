# huzf 面板与 Xray 发布流程

本文说明面板程序与 Xray 内核的版本边界、发布前检查、tag 发布步骤，以及面板读取的两类版本清单。**面板与内核必须分别发布；两个仓库中的 tag 版本号互不约束。**

## 1. 发布关系与适用范围

| 发布对象 | 源码仓库 | 版本清单 | 触发发布方式 |
|---|---|---|---|
| huzf 面板 | [Mr-huzhifei/huzf-vpn](https://github.com/Mr-huzhifei/huzf-vpn) | 根目录 `version.json` | 推送面板仓库的 `vX.Y.Z` tag |
| Xray 内核 | [Mr-huzhifei/huzf-Xray](https://github.com/Mr-huzhifei/huzf-Xray) | 根目录 `xray-version-list.json` | 推送内核仓库的 `vX.Y.Z` tag |
| Docker 镜像 | 面板源码仓库 | 镜像 tag 来自 GitHub Actions metadata | 手动触发或推送符合格式的 tag |

面板版本（例如 `v1.0.0`）与内核发布版本（例如 `v1.0.0`）仅分别标识各自仓库的发行版。**相同字符串不代表它们是同一个版本、来自同一个 tag 或同一批文件。**

面板源码仓库还包含 `xray-version-list.json` 副本，用于打包与 Docker 构建等流程；安装器和运行中的面板读取的 Xray 清单地址可能是该文件中的固定 raw URL，也可能按构建流程携带清单。修改内核仓库清单时，应检查面板仓库副本与实际消费代码，确认需要同步的文件和部署时机，不能假设所有消费者都自动读取相同快照。

## 2. 通用发布前检查

发布者应在对应仓库完成以下操作：

1. 拉取最新 `main`，确认工作区干净，核对要发布的提交和目标版本 tag。
2. 检查版本清单、工作流、资产文件名与 Release URL 一致。
3. 运行该仓库要求的测试、格式和静态检查。
4. 阅读相关变更记录，确认数据库、安装路径、配置和回滚兼容性。
5. 先提交并推送清单与工作流，再从包含这些文件的提交创建匹配 tag。
6. 等待 GitHub Actions 完成，手动核对每个平台的 Release 资产和下载 URL。

Release/tag 属于对外发布操作。不要覆盖、重打或移动已经发布的 tag，除非项目维护策略明确允许且已评估已有使用者的影响。

## 3. 面板发布（`huzf-vpn`）

面板版本信息由三个文件共同约束：

- `VERSION`：仓库根目录中的发行版本，不带 `v`，例如 `1.0.1`。
- `config/version`：Go 编译嵌入的版本，必须与 `VERSION` 一致。
- `version.json`：安装器使用的面板发布清单，`version` 应与 Git tag 完全一致，例如 `v1.0.1`；`assets` URL 应指向该 tag 实际发布的文件。

### 发布步骤

1. 将 `VERSION` 和 `config/version` 更新为相同数字版本，例如 `1.0.1`。
2. 更新 `version.json`：版本字段填写 `v1.0.1`，核对各平台下载 URL 中的 tag、目录和资产文件名。
3. 运行必要检查：

   ```bash
   go test ./...
   go vet ./...
   go test -race -shuffle=on ./...
   bash -n install.sh && bash -n update.sh && bash -n huzf.sh
   git diff --check
   ```

4. 将经过审查的面板源码与清单推送到 `main`。
5. 从包含以上修改的提交创建、推送 tag：

   ```bash
   git tag v1.0.1
   git push origin v1.0.1
   ```

6. `release.yml` 会先运行 Go 格式、静态分析与测试，再构建面板平台包。构建 job 由版本 tag 触发，普通 `main` 提交只运行分析/测试，不发布面板 Release。
7. 核对 GitHub Release 内的 Linux 压缩包和 Windows ZIP 与 `version.json` 中列出的文件及 URL 完全一致。
8. 如果同时发布 Docker 镜像，检查 `.github/workflows/docker.yml` 的实际触发条件、目标镜像 tag 和平台列表。镜像 Release 与面板安装包 Release 是不同产物。

面板发行包包含面板程序、管理脚本、服务文件、版本标记及打包时携带的内核版本元数据；面板升级不应被描述为必然替换现有数据或自动切换内核。部署升级前仍应备份并遵循对应版本的兼容说明。

## 4. Xray 内核发布（`huzf-Xray`）

Xray 内核在独立仓库发布。其版本清单 `xray-version-list.json` 的 `version` 与 Git tag 对应；每个平台 `assets` URL 需要指向该 tag 下实际存在的裸二进制文件。

### 发布步骤

1. 在 `huzf-Xray` 中规划新的仓库发行版本，例如 `v1.1.0`。不要直接使用面板版本作为内核上游版本。
2. 更新 `xray-version-list.json`：增加相应版本记录、为各平台填入该 tag 下的 Release URL，并使恰好一个条目为 `current: true`。
3. 若要更新上游 Xray，修改 `.github/workflows/release.yml` 中的 `UPSTREAM_TAG`，并核对每个平台上游压缩包名称、内部二进制名称和输出资产名。
4. 检查流程会否为所有清单平台生成相应文件。当前工作流固定声明 Linux/Windows 资产表，并不会仅凭 manifest 自动推导其输出矩阵；修改支持架构时要同步更新工作流和版本清单。
5. 提交并推送工作流与清单到 `main`，再从该提交创建并推送匹配的 `vX.Y.Z` tag。
6. `release.yml` 校验 tag 格式和清单是否包含对应版本，然后下载上游二进制、重命名并上传 Release。核对 Actions 日志与实际 Release 资产。
7. 发布完成后，回到面板仓库，确认部署会使用的 Xray 清单副本或固定 raw URL 是否需要同步，并在受控环境验证获取、权限、版本识别与回滚。

当前工作流的 `workflow_dispatch` 会执行工作流任务，但不会仅凭“手动运行”创建一个新的版本 tag；发布资产时使用的是工作流所处的 ref tag。手动运行前必须选择正确的版本 tag，并确保该 tag 中清单已包含该版本。

当前 `.github/workflows/release.yml` 固定的上游 tag 为 `v26.4.25`。它会在 Linux x86-64 runner 上提取 `xray-linux-amd64` 并验证 `-version`，但不会因此自动完成所有架构的运行测试、签名或校验和生成。

### 回滚准备

内核发布前保留之前 Release 与清单版本。升级验证失败时，先通过已知可信的旧版本资产恢复与目标架构对应的二进制，再确认文件可执行、面板版本标记正确、Xray 服务可正常重启。未经备份，不要在生产环境上直接覆盖唯一可用的内核文件。

## 5. 版本清单结构

### 面板：`version.json`

用于发现面板包。典型字段：

```json
{
  "version": "v1.0.0",
  "assets": {
    "linux-amd64": "https://github.com/Mr-huzhifei/huzf-vpn/releases/download/v1.0.0/huzf-linux-amd64.tar.gz",
    "windows-amd64": "https://github.com/Mr-huzhifei/huzf-vpn/releases/download/v1.0.0/huzf-windows-amd64.zip"
  }
}
```

完整平台键与地址以面板仓库根目录 `version.json` 为准。每个 URL 的 tag 和文件名必须与对应 GitHub Release 资产相同。

### Xray：`xray-version-list.json`

用于发现内核版本，包含 `versions` 数组；每条记录含 `version`、可选 `current` 和平台到裸二进制 URL 的 `assets` 映射。示意：

```json
{
  "versions": [
    {
      "version": "v1.0.0",
      "current": true,
      "assets": {
        "linux-amd64": "https://github.com/Mr-huzhifei/huzf-Xray/releases/download/v1.0.0/xray-linux-amd64",
        "windows-amd64": "https://github.com/Mr-huzhifei/huzf-Xray/releases/download/v1.0.0/xray-windows-amd64.exe"
      }
    }
  ]
}
```

完整 schema 与平台列表请分别检查 `huzf-vpn/xray-version-list.json` 与 `huzf-Xray/xray-version-list.json`。这两份文件是可能不同时间更新的副本；不要在只修改一份后，假设所有安装和升级渠道都会看到同一内容。

## 6. 发布核对清单

### 面板 Release

- [ ] `VERSION` 与 `config/version` 一致，均不带 `v`。
- [ ] `version.json.version` 与待推送的 `vX.Y.Z` tag 一致。
- [ ] 面板各平台下载 URL 的 tag 与资产名称正确。
- [ ] 测试、格式、静态分析与安装脚本检查已完成。
- [ ] Release 资产已上传，清单中所有 URL 都指向现存文件。
- [ ] Docker 工作流是否发布以及目标 GHCR tag 已单独核对。

### Xray Release

- [ ] 内核版本在 `huzf-Xray` 独立版本序列中规划。
- [ ] `xray-version-list.json` 中存在与 Git tag 相同的 `version`。
- [ ] `current: true` 最多只有一个，平台键与资产 URL 完整。
- [ ] `.github/workflows/release.yml` 的上游 tag 与每个平台压缩包路径经过核实。
- [ ] Xray Release 中实际上传的资产名与清单路径一一对应。
- [ ] 面板仓库中的清单副本或固定 URL 是否需要同步已明确。
- [ ] 已准备旧版本恢复办法，未把编译/发布成功误当作全架构已测试。

## 7. 许可与风险说明

面板源码及其第三方依赖的许可范围，以仓库根目录 `LICENSE`、文件中的版权声明和各上游项目许可证为准。Xray 内核发布流程另涉及上游预编译文件，发行前应核对上游许可证、版权通知与分发要求。本文仅描述工程流程，不构成法律意见。

请只在你有权使用的系统和网络环境中部署。发布者和部署者应分别评估供应链、下载来源、密钥保护、TLS、数据备份和适用法规风险；项目按“现状”提供，不作稳定性或适用性保证。
