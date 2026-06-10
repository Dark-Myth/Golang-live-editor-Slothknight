# SlothKnight: Desktop-Class Visual IDE for Go

SlothKnight is a production-grade visual exploration and static analysis IDE designed specifically for Go codebases. By constructing SSA call graphs and rendering them in a highly optimized 5-pane editor workspace, SlothKnight helps engineers map control flow, trace variables, navigate call paths, and explore package dependencies with zero latency.

---

## Key Features

- **5-Pane IDE Workspace Layout**: Features a persistent Left Activity Bar, Left Sidebar (Search, Settings), central Graph Canvas with tabbed navigation, Right Collapsible Sidebar (Details, Source Code, Tracer), and Right Activity Bar.
- **High-Performance Async Layout Engine**: Leverages web-worker-based Dagre layout offloading to render 80,000+ nodes and edges smoothly without blocking the main UI thread.
- **Compound Graph Nesting (Architecture View)**: Groups SSA functions inside expandable/collapsible package containers, enabling macro package-level architecture scoping.
- **Multi-Tab Architecture & State Preservation**: Restores graph positions, active node selection highlights, and expanded nodes instantly across workspace tabs with full layout state persistence.
- **Diagnostics Pathfinder & Blast Tracer**: Computes simple call paths (BFS) and traces parameter propagation blast radiuses across definition-use chains.
- **Production-Ready Licensing**: Features a secure, asymmetric (RS256) JWT-based licensing model. The IDE starts in a locked state, requiring validation against the centralized Cloud License Registry or a stored local license key.

---

## Directory Structure

The project is organized into three major components:

- [/backend](file:///d:/Slothknight/backend): Go-based AST/SSA daemon, public server endpoint, and license verification middleware.
- [/frontend](file:///d:/Slothknight/frontend): React/Next.js visual user interface, React Flow implementation, and custom line-by-line tokenized code viewer.
- [/slothknight-license-registry](file:///d:/Slothknight/slothknight-license-registry): Centralized Cloudflare Worker license registry handling OTP verification, one-time activation, and RS256 private key signature generation.

---

## Architecture & Licensing Model

SlothKnight divides operations between local analysis, local license middleware verification, and remote cloud validation:

```mermaid
graph TD
    subgraph Client App [SlothKnight Application]
        F[React Flow / Visual IDE] <--> H[Activation Screen / API Client]
        H <--> |HTTP Proxy /api/license/activate| M[Go Backend Proxy & Middleware]
        M --> |Local Verification| L[Read/Write %APPDATA%/slothknight/license.jwt]
    end

    subgraph Cloud Infrastructure [Cloud License Service]
        M --> |Secure RS256 Proxy| CW[Cloudflare Worker License Registry]
        CW <---> |Validate / Delete Key| KV[(Cloudflare KV OTP Store)]
    end
    
    style Client App fill:#f9f9f9,stroke:#333,stroke-width:2px
    style Cloud Infrastructure fill:#e1f5fe,stroke:#0288d1,stroke-width:2px
```

### Licensing Mechanics

1. **Zero-Trust Asymmetric Signature Verification**:
   - The Go daemon embeds a 2048-bit RSA Public Key.
   - Activation requests are proxied securely to the Cloudflare Worker which holds the corresponding Private Key.
   - The Worker verifies the OTP against a Cloudflare KV namespace. If valid, the OTP is deleted immediately (one-time activation) and a signed 30-day JWT is generated.
   - The local Go daemon validates the JWT signature *locally* using the embedded public key before writing it to disk.

2. **Cross-Platform Storage**:
   - Stored under `os.UserConfigDir()/slothknight/license.jwt` (e.g. `%APPDATA%\slothknight\license.jwt` on Windows or `~/.config/slothknight/license.jwt` on Linux/macOS).
     
---
| # | License Key (Format: `SK-XXXX-XXXX-XXXX-XXXX`) |
|---|---|
| 1 | `SK-42CF-DB16-4812-1166` |
| 2 | `SK-9C3C-9A23-BCD3-7F68` |
| 3 | `SK-8423-56F4-C09F-B9BA` |
| 4 | `SK-5BB8-F3D1-2563-F737` |
| 5 | `SK-22BD-78AE-ED5F-4910` |
| 6 | `SK-EEEF-CEEF-89D3-6B9B` |
| 7 | `SK-A93B-7DAF-3595-4E3B` |
| 8 | `SK-1B5C-F6E4-9773-59C0` |
| 9 | `SK-3A88-30DC-2A89-01B0` |
| 10 | `SK-EC36-75E3-B2FE-65E1` |
| 11 | `SK-E2B6-CD48-0F57-830E` |
| 12 | `SK-DB17-EECD-7BB8-B75D` |
| 13 | `SK-4A38-51D9-2672-45FC` |
| 14 | `SK-F42A-0345-28AD-C07D` |
| 15 | `SK-D09C-B5A3-56C6-B65E` |
| 16 | `SK-E4A8-7333-2C60-9A2C` |
| 17 | `SK-1000-E268-D263-9297` |
| 18 | `SK-6791-4D02-6090-A00D` |
| 19 | `SK-59B2-D5FD-A816-C0AC` |
| 20 | `SK-DE17-DFAA-7A37-88AF` |
