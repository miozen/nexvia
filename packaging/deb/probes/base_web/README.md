# Web 与凭据安全来宾探针

用于 `BASE-07：Web 日常使用、基础权限及凭据安全`。在独立无外网 `nexvia-base07-*` Debian KVM 来宾安装基础 DEB，通过初始化向导创建一次性管理员 `labadmin`。使用隔离 LAN 客户端命名空间 `baseclient`，通过来宾本机证书实施 HTTPS 服务端身份校验。随机实验凭据仅保留于来宾。

探针通过真实 HTTP 请求验证角色、CSRF、会话列表及撤销、最后可用管理员、密码更改、账号禁用、TOTP 启用确认、登录及恢复码跨进程重启单次消费、配置秘密遮蔽和 SQLite 文件权限。执行需要在来宾内设置临时 `NEXVIA_TEST_PASSWORD`，通过 `ip netns exec baseclient` 运行 Python 脚本；正常结束后销毁来宾。不得用于日常生产账号。
