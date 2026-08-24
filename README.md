# Custom DNS Resolver 🌐

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://go.dev/)
[![Low Level Networking](https://img.shields.io/badge/Networking-UDP%20Sockets-336699?style=for-the-badge)](https://en.wikipedia.org/wiki/User_Datagram_Protocol)
[![Protocol](https://img.shields.io/badge/Protocol-DNS-FFD700?style=for-the-badge)](#)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)](https://opensource.org/licenses/MIT)

A low-level, from-scratch DNS resolver built in pure Go. This project bypasses standard library HTTP/DNS clients to manually construct binary DNS queries, interface directly with UDP sockets, and deserialize raw byte responses from Cloudflare's public resolver.

## 🚀 The Tech Real: How it Works

Under the hood, this project manually implements the core specifications of the Domain Name System (RFC 1035):

- **Binary Header Construction:** Manually constructs the mandatory 12-byte DNS header, generating a randomized 16-bit ID and setting bit-level flags (`0x0100` for standard recursive queries).
- **Domain Name Encoding:** Parses human-readable domain strings (e.g., `google.com`) into raw DNS QNAME format, prepending length bytes to each label and terminating with a `0x00` byte.
- **Raw UDP Sockets:** Opens a direct UDP socket to Cloudflare's `1.1.1.1:53` via `net.DialUDP`, writing the raw byte buffer over the network with a strict 5-second deadline.
- **Byte-Level Deserialization:** Reads the raw 512-byte response directly from the socket and manually offsets a cursor to leap over the original query. It parses the Answer Count, jumps DNS name pointers, and extracts the 4-byte A Record (IPv4) data.

## ⚡ Tech Stack

- **Backend System:** Pure `Go`.
- **Networking:** `net` package for raw UDP socket dialing and connection management.
- **Data Manipulation:** `encoding/binary` for precise Big-Endian byte structuring and parsing.
- **Buffers:** `bytes.Buffer` for raw byte manipulation and payload construction.

## 🛠️ Quick Start

Want to resolve domains directly from the terminal?

```bash
# Clone the repository
git clone https://github.com/gummybearansh/Cracked-Protocol.git
cd 06-Custom-DNS-Resolver

# Compile the binary
go build -o resolver main.go

# Run the resolver
./resolver google.com
```

## 🎮 Interacting with the System

When executing the binary, it will display the full byte-level footprint of the operation:

```text
Hex Request:
12340100000100000000000006676f6f676c6503636f6d0000010001

40 sized request sent
56 sized response received:
...

IP Resolved:
142.250.190.46
```

<br>
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=timeGradient&height=120&section=footer&text=Built%20by%20Gummybearansh:%20Building%20uncompromising%20backend%20infrastructure&fontSize=24&fontAlignY=38&animation=fadeIn" width="100%"/>
</div>
