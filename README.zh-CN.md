<div align="center">
  <img src="assets/logo.svg" alt="Duranki 项目标志" width="240" />

  <h1>Duranki</h1>
  <p><strong>The Bond Between Worlds. · 天地之纽</strong></p>
  <p><a href="README.md">English</a> | 简体中文</p>
</div>

Duranki 是一个使用 Go 编写的、配置驱动的多协议 VPN 引擎。项目名称源自古代苏美尔的 Dur-an-ki 概念，寓意连接天地的纽带。

项目旨在深入探索独立网络之间如何通过虚拟隧道建立通信，涵盖数据包传输、操作系统网络栈、身份认证、密钥交换及加密数据传输。

## 设计原则

- **单二进制：** 客户端与服务端共用同一个可执行文件。
- **配置驱动：** 通过一份 TOML 配置文件决定运行模式与协议，无需子命令。
- **Pure Go 优先：** 使用 Go 实现核心协议逻辑，复用成熟密码学基础库，尽量减少 CGO 和外部依赖。
- **Linux 优先：** 默认在 macOS 上开发，初期在 Linux 上验证网络实现，后续扩展 macOS 和 Windows 运行支持。
- **无界面：** 当前不考虑 GUI、数据库及管理 API。
- **协议互通：** 以兼容成熟的标准协议实现为目标。

## 目标协议

| 协议 | 实现范围 | 状态 |
| --- | --- | --- |
| WireGuard | 握手、Peer 管理、加密传输 | 计划中 |
| IKEv2/IPsec | IKEv2、ESP、安全关联 | 计划中 |
| OpenVPN（SSL/TLS VPN） | TLS 控制通道与加密数据通道 | 计划中 |

## 开发路线

- [ ] Linux TUN 设备与原始 IP 数据包读写
- [ ] 基础点对点 UDP 隧道（仅限隔离实验环境）
- [ ] 支持双向认证的实验性 TLS 隧道
- [ ] WireGuard 协议实现与互通测试
- [ ] IPsec ESP 与 Linux XFRM
- [ ] IKEv2 协商与互通测试
- [ ] OpenVPN 协议实现与互通测试
- [ ] 安全测试、模糊测试与性能优化
- [ ] macOS 与 Windows 运行支持

## 计划使用方式

```bash
./duranki
./duranki -c config.toml
```

默认配置文件为 `config.toml`，客户端或服务端模式以及协议类型均由配置文件决定。以上命令仅表示预期的运行接口，尚未实现。

## 项目状态

Duranki 目前处于初始设计阶段，定位为协议研究与学习项目，尚不具备生产级 VPN 能力。实验性协议实现必须经过完整的协议互通测试与安全审计后，方可考虑生产使用。
