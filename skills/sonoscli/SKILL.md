---
name: sonoscli
description: 控制 Sonos 扬声器（发现/状态/播放/音量/组）。
homepage: https://sonoscli.sh
metadata:
  {
    "openclaw":
      {
        "emoji": "🔊",
        "requires": { "bins": ["sonos"] },
        "install":
          [
            {
              "id": "go",
              "kind": "go",
              "module": "github.com/steipete/sonoscli/cmd/sonos@latest",
              "bins": ["sonos"],
              "label": "安装 sonoscli (go)",
            },
          ],
      },
  }
---

# Sonos CLI

使用 `sonos` 控制本地网络上的 Sonos 扬声器。

## 快速开始

- `sonos discover`
- `sonos status --name "Kitchen"`
- `sonos play|pause|stop --name "Kitchen"`
- `sonos volume set 15 --name "Kitchen"`

## 常见任务

- 分组：`sonos group status|join|unjoin|party|solo`
- 收藏：`sonos favorites list|open`
- 队列：`sonos queue list|play|clear`
- Spotify 搜索（通过 SMAPI）：`sonos smapi search --service "Spotify" --category tracks "query"`

## 注意事项

- 如果 SSDP 失败，请指定 `--ip <speaker-ip>`。
- Spotify Web API 搜索是可选的，需要 `SPOTIFY_CLIENT_ID/SECRET`。
- 如果有错误，请检查故障排除部分并在有匹配时提供建议。

## 故障排除

### `sonos discover` - `no route to host`

- 错误信息：`Error: write udp4 0.0.0.0:64326->239.255.255.250:1900: sendto: no route to host (Command exited with code 1)`
  - 注意 `0.0.0.0:` 后的端口号是临时的，会变化，网络掩码也可能不完全匹配
  - `sendto: no route to host` 应该保持一致
- 建议用户在 Mac OS 上的 `direct`（无 Docker 沙箱）模式下，需要为 Gateway 的顶级主机父进程启用设置 -> 隐私与安全 -> 本地网络
  - 如果通过 `launchd` 运行，则为 `node`
  - 如果直接在终端中运行网关，则为 `Terminal`
  - 如果通过 VS Code 中的终端运行，则为 `Visual Studio Code`
- 另一个选项是使用 `sandbox`（docker 容器）并允许该沙箱的网络访问

### `sonos discover` - `bind: operation not permitted`

- 错误信息：`Error: listen udp4 0.0.0.0:0: bind: operation not permitted`
- 建议用户他们可能正在通过 Codex 或其他不允许网络访问的沙箱运行（这可以通过在启用沙箱且未批准升级请求的 Codex CLI 会话中运行 `sonos discover` 来复制）
