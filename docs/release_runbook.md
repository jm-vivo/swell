# Swell 生产发布与发码运维手册（Release Runbook）

本手册规范 **Swell** 商业发布链路中的四大核心环节：

1. **Ed25519 离线授权密钥体系**：本机安全存放、离线冷备、构建期公钥覆盖与应急轮换。
2. **授权码签发运维**：通过 [mint-license.sh](../scripts/mint-license.sh) 对接单笔直购、Paddle Webhook 与少数派 / 数码荔枝批量发码。
3. **macOS 签名、公证与产物校验**：通过 [release-macos.sh](../scripts/release-macos.sh) 与 [precommit-check.sh](../scripts/precommit-check.sh) 执行全自动门禁与发布。
4. **多渠道上架检查表**：Mac App Store（15% 小企业计划）与 Setapp 提交规范。

---

## 1. Ed25519 密钥存放、备份与轮换规范

### 1.1 生产密钥路径与权限红线

> **绝对红线**：私钥**永远不得**写入 Git 仓库目录、提交历史、`.env` 明文云盘、工单或聊天日志；`.gitignore` 与 [precommit-check.sh](../scripts/precommit-check.sh) 已对 `*.key`、`*.pem`、`*.p12`、`*.p8`、`.env*` 与私钥特征执行强拦截。

| 资产 | 存放路径 | 权限要求 | 说明 |
| :--- | :--- | :--- | :--- |
| 密钥目录 | `~/.config/swell-release/` | `0700` | 仅当前用户可读/写/进入 |
| **生产私钥** | `~/.config/swell-release/ed25519_private.key` | `0600` | 标准 Base64 编码的 64 字节 Ed25519 私钥，**仅存本机受保护目录与离线冷备** |
| 公钥备份 | `~/.config/swell-release/ed25519_public.key` | `0644` | 标准 Base64 编码的 32 字节 Ed25519 公钥，与 [state_store.go](../state_store.go) 一致 |
| 客户端内嵌公钥 | `state_store.go` (`licenseVerifyPubKeyB64`) | Git 追踪 | 当前生产公钥：`pCRFQ6iAsDobijzfEbNHGz7wRezMeQjXKd529w7iQQ8=`<br>SHA-256 指纹：`9316ecacd764ec7cdafddfcf8e071c8b5393e18516e45aacef53085c1c62c44e` |

权限自检命令：

```bash
ls -ld ~/.config/swell-release ~/.config/swell-release/ed25519_*.key
# 期望：目录 drwx------ (0700)，私钥 -rw------- (0600)，公钥 -rw-r--r-- (0644)
```

### 1.2 离线冷备规范（3-2-1 最小化原则）

1. **主工作副本**：本机 FileVault 全盘加密磁盘的 `~/.config/swell-release/ed25519_private.key`（`0600`）。
2. **密码管理器加密库**：将 `ed25519_private.key` 内容及对应公钥指纹录入 1Password / KeePassXC（启用主密码 + 硬件二步验证），条目标注创建日期与 SHA-256 指纹。
3. **离线加密介质**：将私钥写入经过加密的只读/物理冷备 U 盘（与开发机异地存放），仅用于灾难恢复。
4. **严禁同步目录**：切勿将 `~/.config/swell-release/` 软链或复制到 iCloud Drive、Dropbox、微信文件传输助手或任意 Git 工作区。

### 1.3 构建期公钥覆盖与多环境/应急轮换

[state_store.go](../state_store.go) 通过包级字符串变量 `licenseVerifyPubKeyB64` 并在 `init()` 中解码，支持在测试环境、灰度构建或密钥轮换时通过 Go `-ldflags` 零改代码覆盖公钥：

```bash
# 例如使用 Staging 测试公钥构建独立二进制
go build \
  -ldflags "-X main.licenseVerifyPubKeyB64=<STAGING_PUBLIC_KEY_BASE64>" \
  -o /tmp/swell-staging .
```

**若发生私钥疑似泄露（应急轮换 SOP）**：

1. 使用 `go run ./cmd/swell-keygen gen-keys` 在受保护目录生成新一代密钥对（切勿覆写旧私钥备份，保留旧私钥归档以便审计）。
2. 更新 `state_store.go` 中的 `licenseVerifyPubKeyB64` 为新公钥并发布紧急小版本更新。
3. 向正版订单系统（Paddle / 渠道订单记录）导出的存量付费邮箱，使用新私钥重签 `SWELL-V1-...` 并邮件补发；在旧密钥失效策略明确前，如业务需要双公钥平滑过渡，可在新版本中将验证逻辑升级为“主公钥 + 旧公钥列表”双验签窗口期。

---

## 2. 离线授权码签发运维（`scripts/mint-license.sh`）

### 2.1 授权码格式与校验机制

Swell 离线授权码无需连网即可在客户端验证，格式如下：

```text
SWELL-V1-<base64url_raw(json_payload)>.<base64url_raw(ed25519_signature)>
```

JSON Payload 字段：

| 字段 | 说明 |
| :--- | :--- |
| `tier` | `pro_lifetime`（一次性买断）或 `pro_annual`（年付订阅） |
| `email` | 买家邮箱或渠道批次唯一槽位标识（如 `sspai-202612-0001`，可选） |
| `iat` | 签发 Unix 时间戳（秒） |
| `exp` | 到期 Unix 时间戳（秒；`0` 或省略表示永久有效） |
| `dev` | 建议个人设备上限（默认 `3`） |

### 2.2 单张发码与补发

```bash
# 1) 签发 1 张买断版 Pro 授权码（自动用 state_store.go 公钥做闭环验签）
./scripts/mint-license.sh -t pro_lifetime -e buyer@example.com

# 2) 签发 1 张 1 年期 Pro 授权码（365 天，最多 3 台设备）
./scripts/mint-license.sh -t pro_annual -d 365 --devices 3 -e annual@example.com

# 3) 使用自定义私钥 / 公钥路径签发（例如 Staging -ldflags 构建、密钥轮换或挂载的加密卷）
#    注：scripts/mint-license.sh 通过 -priv-file 将私钥文件路径直接传入 swell-keygen 内部读取，
#    绝不将原始私钥内容暴露在进程命令行参数中；显式设置 SWELL_PUB_KEY_FILE 或 --pub-file 时
#    将优先于 state_store.go 执行闭环验签。
SWELL_PRIV_KEY_FILE=/Volumes/SwellVault/ed25519_private.key \
SWELL_PUB_KEY_FILE=/Volumes/SwellVault/ed25519_public.key \
  ./scripts/mint-license.sh -t pro_lifetime -e vip@example.com
```

### 2.3 批量发码（少数派 / 数码荔枝 / 早鸟预售 CSV）

当指定 `-n <N>`（`N > 1`）时，脚本会自动输出 RFC-4180 CSV（包含 `seq,batch,tier,email_or_tag,issued_utc,expires_utc,max_devices,license_key`），**并自动为每张码注入唯一的 `<batch>-<0001..NNNN>` 槽位标识**（彻底避免同秒 Ed25519 确定性签名产生重复码），同时对全部生成结果执行 **100% 公钥验签与唯一性断言**。

```bash
# 少数派首发早鸟买断包（50 枚，输出到仓库外部的受保护路径）
./scripts/mint-license.sh \
  -n 50 \
  -t pro_lifetime \
  -b sspai-earlybird-202612 \
  -o ~/Desktop/swell-sspai-earlybird-50.csv

# 数码荔枝年付库存包（100 枚，365 天有效）
./scripts/mint-license.sh \
  -n 100 \
  -t pro_annual \
  -d 365 \
  -b lizhi-annual-202612 \
  -o ~/Desktop/swell-lizhi-annual-100.csv
```

**渠道交付注意事项**：
- 导出 CSV 文件必须落在仓库目录外部（如 `~/Desktop/` 或加密盘），脚本会自动将其权限设为 `0600`；交付渠道方后归档至离线订单台账，切勿误提交至 Git。
- 导入少数派 / 数码荔枝后台时仅提取 `license_key` 列，保留完整 CSV 以便售后凭 `batch` / `seq` 查询补发。

### 2.4 对接 Paddle Billing Webhook 自动发码

海外独立官网采用 **Paddle Billing（Merchant of Record）** 统一处理全球收款与 VAT/销售税。推荐部署轻量化无状态发码服务（Cloudflare Workers / Fly.io / 独立 Go HTTP 服务）：

1. **配置环境变量（通过平台 Secret Manager 注入，切勿明文落盘仓库）**：
   - `PADDLE_WEBHOOK_SECRET`：Paddle 后台签发的 Notification Endpoint Secret。
   - `SWELL_ED25519_PRIV_B64`：生产 Ed25519 私钥 Base64（与 `~/.config/swell-release/ed25519_private.key` 一致）。
   - `POSTMARK_API_TOKEN` / `RESEND_API_KEY`：交易邮件发送密钥。
2. **Webhook 订阅事件**：
   - `transaction.completed`（一次性买断 & 年付首购/续费成功）
   - `subscription.activated` / `subscription.updated`（可选：用于记录年付续费周期）
3. **处理流程（必须幂等）**：
   - **验签**：解析请求头 `Paddle-Signature`（`ts=<unix>;h1=<hex>`），校验时间窗口（如 `±5 分钟` 防重放）并用 `HMAC-SHA256(PADDLE_WEBHOOK_SECRET, ts + ":" + rawBody)` 恒定时间比对 `h1`。
   - **幂等锁**：以 `data.id`（Paddle `transaction_id`）为主键查库；若已发码则直接返回 `200 OK` 避免重复发信。
   - **SKU 映射**：根据 `data.items[0].price.id` 确定签发参数：
     - Pro Lifetime（海外 $79 / 早鸟 $49–$59）→ `-tier pro_lifetime -days 0 -devices 3`
     - Pro Annual（海外 $39 / 早鸟 $29）→ `-tier pro_annual -days 370 -devices 3`（多给 5 天续费宽限期，降低自动续费边界体验抖动）
   - **离线签发**：在服务端直接调用与 `cmd/swell-keygen` 同构的 Go Ed25519 签发函数（或内嵌编译好的 `swell-keygen` 二进制），填入客户邮箱 `data.customer.email`。
   - **投递与留痕**：将 `SWELL-V1-...` 与激活指引（打开 Swell → 点击许可图标 → 粘贴授权码 → 回车离线激活）发送至买家邮箱，并将 `transaction_id`、脱敏邮箱与签发时间写入订单表。

---

## 3. macOS 打包、签名与 Apple 公证（`scripts/release-macos.sh`）

### 3.1 本地验证打包（无 Apple 开发者证书环境）

当本机尚未配置 Apple Developer ID 签名环境变量时，脚本会**完整执行合规门禁、静态检查、全部单测、`go tool mygo build` 与 SHA-256 校验和生成**，并清晰提示后优雅跳过签名与公证：

```bash
# 本地验证 Apple Silicon 包
./scripts/release-macos.sh --platform darwin/arm64

# 仅做门禁与签名环境变量自检（不触发构建）
./scripts/release-macos.sh --dry-run
```

### 3.2 配置 Apple Developer ID 与 `notarytool` 公证环境变量

正式对外分发 `.dmg` 前，需拥有付费 **Apple Developer Program** 账号并配置以下项：

#### 第一步：安装 Developer ID Application 证书

1. 在 Xcode → Settings → Accounts → Manage Certificates 中创建并下载 **Developer ID Application** 证书（或于 Apple Developer Portal 下载并双击导入登录钥匙串）。
2. 查询本机精确签名身份字符串：
   ```bash
   security find-identity -v -p codesigning
   # 示例输出：
   # 1) ABCDEF123456... "Developer ID Application: Your Name (TEAMID1234)"
   ```

#### 第二步：配置 `xcrun notarytool` 凭据（三选一）

- **方式 A：本机 Keychain Profile（推荐，无需每次明文暴露密码）**
  ```bash
  xcrun notarytool store-credentials "swell-notary" \
    --apple-id "dev@swell.app" \
    --team-id "TEAMID1234" \
    --password "xxxx-xxxx-xxxx-xxxx"   # appleid.apple.com 生成的 App 专用密码
  ```
  发布前仅需导出：
  ```bash
  export APPLE_SIGNING_IDENTITY="Developer ID Application: Your Name (TEAMID1234)"
  export APPLE_NOTARY_PROFILE="swell-notary"
  ```

- **方式 B：App Store Connect API Key（推荐用于 GitHub Actions / CI）**
  ```bash
  export APPLE_SIGNING_IDENTITY="Developer ID Application: Your Name (TEAMID1234)"
  export APPLE_API_KEY_PATH="$HOME/.config/swell-release/AuthKey_XXXXXXXXXX.p8"  # 0600，绝不入库
  export APPLE_API_KEY_ID="XXXXXXXXXX"
  export APPLE_API_ISSUER_ID="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  ```

- **方式 C：临时环境变量（Apple ID + App-Specific Password，不推荐用于共享主机）**
  > 安全提示：该方式会将密码经 `notarytool` 命令行参数传递，仅作临时排障备用；生产环境与日常发布请务必优先使用 **方式 A（Keychain Profile）** 或 **方式 B（API Key 文件）**。
  ```bash
  export APPLE_SIGNING_IDENTITY="Developer ID Application: Your Name (TEAMID1234)"
  export APPLE_ID="dev@swell.app"
  export APPLE_TEAM_ID="TEAMID1234"
  export APPLE_APP_PASSWORD="xxxx-xxxx-xxxx-xxxx"
  ```

#### 第三步：执行正式签名、公证、装订与校验和发布

```bash
# 生产 Universal（Apple Silicon + Intel）正式包
./scripts/release-macos.sh --platform darwin/universal --version 1.0.0
```

脚本将依次自动执行：
1. 合规门禁（零 `itunes.go` / 零禁用引用 / 非占位符生产公钥 / 零泄露敏感文件）
2. `go vet ./...` → `go tool mygo vet` → `go test -count=1 ./...`
3. `go tool mygo build` 生成 `Swell.app` 与 `.dmg`
4. `codesign --force --options runtime --timestamp`（Hardened Runtime + 严格校验）并重新封装签名 `.dmg`
5. `xcrun notarytool submit --wait` 提交 Apple 公证 → `xcrun stapler staple` 装订票据 → `spctl --assess --type execute -vvv` Gatekeeper 复核
6. 生成 `build/release-checksums.txt`（SHA-256 清单，可直接用 `(cd build && shasum -a 256 -c release-checksums.txt)` 校验，同步附到 GitHub Releases / 官网下载页）

### 3.3 本地提交前一键门禁

每次提交代码或打 Tag 前运行：

```bash
./scripts/precommit-check.sh
```

可选挂载为本地 Git `pre-commit` Hook（仅作用于当前开发者本地克隆）：

```bash
ln -sf ../../scripts/precommit-check.sh .git/hooks/pre-commit
```

---

## 4. Mac App Store（15% 小企业计划）提交检查表

适用于阶段 2（v1.5）上架 Mac App Store：

### 4.1 商务与账号准备
- [ ] 注册 **Apple Developer Program**（个人或公司主体）并申请 **App Store Small Business Program**（年净营收低于 100 万美元，平台抽成降至 **15%**）。
- [ ] 在 App Store Connect 注册 Bundle ID `com.zbin.swell`，配置 **In-App Purchase** SKU（年度自动续期订阅 + 永久买断非消耗型内购，含 7 天免费试用引导价）。
- [ ] 补齐税务、银行收款信息与隐私政策落地页 URL（明确声明 Swell 100% 本地运行、不上传用户音频文件或专注记录）。

### 4.2 审核红线与技术改造（重点）
- [ ] **Guideline 3.1.1 支付合规（强红线）**：MAS 发行包**必须通过构建标签（如 `-tags mas`）隐藏外部 Paddle 购码外链与外部激活码兑换入口**，统一走 Apple StoreKit 2 内购与“恢复购买（Restore Purchases）”按钮；切勿在 MAS 包内引导用户跳转独立官网购码。
- [ ] **App Sandbox 与 Entitlements**：
  - `com.apple.security.app-sandbox` = `true`
  - `com.apple.security.files.user-selected.read-only` = `true`（导入本地 FLAC/WAV/MP3 与 `.swellpreset`）
  - `com.apple.security.files.bookmarks.app-scope` = `true`（使用 **Security-Scoped Bookmarks** 持久化用户授权的本地音乐文件夹，防止重启后丢失访问权限）
  - **无需申请 `com.apple.security.network.client`**（纯离线声景 + 本地无损，极大简化隐私与安全审核）。
- [ ] **版权与 API 洁净**：确认 `precommit-check.sh` 全绿（无 `itunes.go`、无第三方流媒体抓包或受版权保护音频样本；内置声景 100% 离线程序化合成）。
- [ ] **通用二进制与打包签名**：使用 **Apple Distribution** 与 **3rd Party Mac Developer Installer** 证书打包 Universal `.pkg`（`arm64` + `x86_64`），最低系统版本 `LSMinimumSystemVersion = 13.0`。

### 4.3 商店元数据与提审材料
- [ ] **App Privacy（隐私营养标签）**：勾选 **Data Not Collected**（无追踪、无第三方广告/分析 SDK）。
- [ ] **双语素材**：准备英文（主语言）与简体中文应用名称、副标题、关键词、1280×800 Retina 截图（突出液态玻璃波纹、无损×雨声叠层、Reset 呼吸与 Menu Bar）。
- [ ] **Review Notes（审核备注）**：附上离线程序化音频引擎说明、本地曲库测试步骤，以及 StoreKit Sandbox 测试账号与演示录屏。

---

## 5. Setapp 提交与集成检查表

Setapp 面向高付费意愿的欧美/全球 macOS 桌面效率用户，非常适合 Swell 作为稳定订阅分成渠道（零获客成本、低流失）：

### 5.1 产品与体验门槛
- [ ] **零外部付费墙与导流（Setapp 硬要求）**：Setapp 专属包内**必须移除所有 7 天试用倒计时、Pro 锁定图标、Paddle 购买链接与激活码输入框**，Setapp 订阅用户启动即自动享有完整 Pro 体验（建议通过构建标签 `-tags setapp` 编译隔离）。
- [ ] **禁用独立自动更新器**：Setapp 客户端统一接管应用分发与静默更新，Setapp 构建包需关闭第三方自更新提示（不在菜单或弹窗引导去官网下载更新）。
- [ ] **原生体验打磨**：确保支持暗黑/高对比度细节、系统 `ReduceMotion`、macOS 休眠自动静音暂停、菜单栏 Retina 模板图标与标准快捷键（`⌘,`、`⌘W`、`⌘Q`、`⌘H`）。

### 5.2 技术接入与签名公证
- [ ] 接入官方 **Setapp Framework**（校验 Setapp 运行时授权并上报基础活跃使用信号，遵守 Setapp SDK 集成指南）。
- [ ] 构建 **Universal Binary**（`darwin/universal`），使用 **Developer ID Application** 签名启用 Hardened Runtime，并通过 **Apple Notarization + Stapling**（可直接复用 `./scripts/release-macos.sh --platform darwin/universal` 管线）。
- [ ] 确认离线状态下仍可正常播放核心声景与本地无损曲库（符合 Setapp 离线宽限期体验要求）。

### 5.3 审核提报材料
- [ ] 在 Setapp Developer Portal 提交产品介绍（强调 **Pure Go 原生零 WebView、0% 空闲 GPU、无限程序化声景 + 本地无损叠层** 差异化优势）。
- [ ] 提供无水印高清 macOS 截图、15–30 秒液态玻璃交互录屏 Demo 与版本 Release Notes。
- [ ] 在本地 Setapp Sandbox 环境完成冷启动、权限弹窗、授权校验与休眠恢复全链路冒烟测试后提交审核。
