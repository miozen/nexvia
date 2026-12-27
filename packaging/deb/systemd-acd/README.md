# Debian Stable networkd IPv4 地址冲突修复回移预检

固定 Debian 官方源码版本 `257.13-1~deb13u1`。原生 networkd 继续作为唯一 DHCP 客户端；回移用于补齐先前真实复现的已复现的上游缺陷及必要的重试兼容问题，保留 Debian 原包及其余 systemd 服务。

- `0001-networkd-dhcp4-pending-acd.patch` 回移 [上游 PR 43741](https://github.com/systemd/systemd/pull/43741) 的请求队列、ACD 取消和待处理地址查找修复，仅接入 DHCPv4 租约丢失路径，避免额外改变 DHCPv6、PD、NDISC 的请求生命周期。
- `0002-dhcp4-decline-wire-format.patch` 回移官方 [v260](https://github.com/systemd/systemd/blob/v260/src/libsystemd-network/sd-dhcp-client.c) 的 DECLINE 报文字段与 [v261](https://github.com/systemd/systemd/blob/v261/src/libsystemd-network/dhcp-client-send.c) 的分离 raw socket 发送机制，适配 257 原有 API，避免引入后续版本的 DHCP 大范围重构。

- `0003-dhcp4-decline-retry.patch` 为本地最小适配，依据 [RFC 2131 §4.4.1](https://www.rfc-editor.org/rfc/rfc2131.html#section-4.4.1) 在拒绝冲突地址后清除请求地址提示并至少等待10秒，避免连续请求已拒绝地址。此项未发现现行上游等效实现。

构建脚本要求隔离的 Debian trixie amd64 编译容器，使用官方 systemd 源码包构建依赖、`gpgv`、`debian-keyring` 和 `patchelf`。从 Debian 官方源码目录取得三个固定文件：

- `systemd_257.13-1~deb13u1.dsc`
- `systemd_257.13.orig.tar.gz`
- `systemd_257.13-1~deb13u1.debian.tar.xz`

在容器内运行 `build_networkd_preflight.sh /path/to/source-package /path/to/new-output`，脚本校验固定 SHA256 和 Debian 上传签名，应用三份补丁，按 Debian 原版配置编译单个 networkd 和上游 DHCP 单元测试。输出只用于独立来宾预检；不修改正式 ISO 构建链或现有 systemd 软件包。

独立来宾必须与源码基线的 systemd / libsystemd-shared 版本一致。通过局部 systemd-networkd 服务覆盖在独立测试来宾中启动修正的二进制，保留原软件包文件用于回退。正式候选的制品集成、离线依赖、版本锁定、安全更新及回退需在获准锁定下一正式候选时验证；Debian Stable 提供等效修复后直接采用官方稳定包并撤销该临时回移。
