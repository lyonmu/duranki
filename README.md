<div align="center">
  <img src="assets/logo.svg" alt="Duranki logo" width="240" />

  <h1>Duranki</h1>
  <p><strong>The Bond Between Worlds.</strong></p>
  <p>English | <a href="README.zh-CN.md">简体中文</a></p>
</div>

Duranki is a configuration-driven, multi-protocol VPN engine written in Go. Its name is inspired by the ancient Sumerian concept of Dur-an-ki, the bond between heaven and earth.

The project explores how independent networks communicate through virtual tunnels, from packet transport and operating system networking to authentication, key exchange, and encrypted data transfer.

## Design Principles

- **Single binary:** The same executable runs as a client or a server.
- **Configuration driven:** A single TOML configuration selects the runtime mode and protocol; no subcommands are required.
- **Pure Go first:** Implement core protocol logic in Go, reuse established cryptographic primitives, and minimize CGO and external dependencies.
- **Linux first:** Develop on macOS, validate the initial networking implementation on Linux, and later extend runtime support to macOS and Windows.
- **Headless:** No GUI, database, or management API in the current scope.
- **Interoperability:** Aim for compatibility with established protocol implementations.

## Target Protocols

| Protocol | Scope | Status |
| --- | --- | --- |
| WireGuard | Handshake, peer management, encrypted transport | Planned |
| IKEv2/IPsec | IKEv2, ESP, security associations | Planned |
| OpenVPN (SSL/TLS VPN) | TLS control channel and encrypted data channel | Planned |

## Roadmap

- [ ] Linux TUN device and raw IP packet I/O
- [ ] Basic point-to-point UDP tunnel (isolated lab only)
- [ ] Experimental TLS tunnel with mutual authentication
- [ ] WireGuard protocol and interoperability
- [ ] IPsec ESP and Linux XFRM
- [ ] IKEv2 negotiation and interoperability
- [ ] OpenVPN protocol and interoperability
- [ ] Security testing, fuzzing and performance optimization
- [ ] macOS and Windows runtime support

## Planned Usage

```bash
./duranki
./duranki -c config.toml
```

The default configuration file will be `config.toml`. Client/server mode and protocol selection will be determined by the configuration file. The commands above describe the intended interface, not currently implemented functionality.

## Project Status

Duranki is in the initial design stage. It is an educational and experimental project, not a production-ready VPN. Experimental protocol implementations must undergo comprehensive interoperability testing and security review before production use.
