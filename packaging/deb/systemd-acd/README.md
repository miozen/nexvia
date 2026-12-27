# Debian Stable networkd IPv4 地址冲突修复回移及基础 DEB 集成

固定 Debian 官方源码版本 `257.13-1~deb13u1`。原生 networkd 继续作为唯一 DHCP 客户端；回移补齐先前真实复现的上游缺陷及必要的重试兼容问题，保留 Debian 原包及其余 systemd 服务。

- `0001-networkd-dhcp4-pending-acd.patch` 回移 [上游 PR 43741](https://github.com/systemd/systemd/pull/43741) 的请求队列、ACD 取消和待处理地址查找修复，仅接入 DHCPv4 租约丢失路径，避免额外改变 DHCPv6、PD、NDISC 的请求生命周期。
- `0002-dhcp4-decline-wire-format.patch` 回移官方 [v260](https://github.com/systemd/systemd/blob/v260/src/libsystemd-network/sd-dhcp-client.c) 的 DECLINE 报文字段与 [v261](https://github.com/systemd/systemd/blob/v261/src/libsystemd-network/dhcp-client-send.c) 的分离 raw socket 发送机制，适配 257 原有 API，避免引入后续版本的 DHCP 大范围重构。

- `0003-dhcp4-decline-retry.patch` 为本地最小适配，依据 [RFC 2131 §4.4.1](https://www.rfc-editor.org/rfc/rfc2131.html#section-4.4.1) 在拒绝冲突地址后清除请求地址提示并至少等待10秒，避免连续请求已拒绝地址。此项未发现现行上游等效实现。

构建脚本要求隔离的 Debian trixie amd64 编译容器，使用官方 systemd 源码包构建依赖、`gpgv`、`debian-keyring` 和 `patchelf`。从 Debian 官方源码目录取得三个固定文件：

- `systemd_257.13-1~deb13u1.dsc`
- `systemd_257.13.orig.tar.gz`
- `systemd_257.13-1~deb13u1.debian.tar.xz`

在容器内运行 `build_networkd_preflight.sh /path/to/source-package /path/to/new-output`，脚本校验固定 SHA256 和 Debian 上传签名，应用三份补丁，按 Debian 原版配置编译单个 networkd 和上游 DHCP 单元测试，记录原始源码版本、补丁摘要、可执行文件摘要及 Debian 版权声明。对应官方源码包见 https://deb.debian.org/debian/pool/main/s/systemd/ 。基础 DEB 构建需设置 `NEXVIA_NETWORKD_ACD_DIR=/path/to/new-output`，与原有 Go/Web 制品一并交付；缺少或摘要不符的修复制品使构建失败。正式 release 工作流使用独立 Debian 编译容器。

基础包将修正的二进制置于 `/usr/lib/nexvia/networkd-acd/`，使用 vendor unit drop-in 保留 Debian 原服务的用户、权限和监督设置。启动时仅在 `systemd` 与 `libsystemd-shared` 均为已安装的精确对应版本、回移制品摘要正确时启用回移；因私有 ABI 不保证稳定，其他版本自动使用 Debian 官方可执行文件并持久记录冲突恢复待重新验收。无 dpkg diversion、APT hold 或精确版本依赖，Debian 安全更新可正常进行。更新后应核查 `journalctl -u systemd-networkd` 的回移状态和 `readlink /proc/$(systemctl show -p MainPID --value systemd-networkd)/exe`，并在实际冲突回归通过后再认定恢复可用。

有控制台及恢复点时，管理员可创建 `/etc/nexvia/disable-networkd-acd-backport` 后重启 `systemd-networkd.service`，使用原版 Debian 可执行文件；删除标志后重启恢复匹配版本的回移。重启网络服务可能暂时断流，需安排维护窗口。Debian Stable 提供等效修复后直接采用官方稳定包并撤销该临时回移。不得将回移在版本不匹配时的原生回退等同于冲突修复通过。
