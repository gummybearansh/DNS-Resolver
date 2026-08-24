# Custom DNS Resolver

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://go.dev/)
[![UDP](https://img.shields.io/badge/Network-UDP_Sockets-336699?style=for-the-badge)](#)

> *A from-scratch resolver that manually constructs binary DNS queries and interfaces directly with UDP sockets.*

## 🏗️ Engineering Showcase
- **Binary Headers:** Manually constructs mandatory 12-byte headers and randomized 16-bit IDs (RFC 1035).
- **Domain Encoding:** Parses human strings into length-prefixed raw DNS QNAME formats.
- **Raw Deserialization:** Offsets byte-level cursors over the 512-byte payload to extract 4-byte IPv4 A-Records.

## ⚙️ Tech Stack
- **Core:** Pure Go
- **Binary Manipulation:** `encoding/binary` for precise Big-Endian byte parsing

## 🚀 Steps to Run
1. `git clone https://github.com/gummybearansh/Cracked-Protocol.git`
2. `cd 06-Custom-DNS-Resolver`
3. `go build -o resolver main.go`
4. Execute via `./resolver google.com`

<br>
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=rect&color=timeGradient&height=80&text=Built%20by%20Gummybearansh:%20Building%20uncompromising%20backend%20infrastructure&fontSize=18&fontColor=ffffff&fontAlignY=50" width="100%"/>
</div>
