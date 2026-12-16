# Builds claude-desktop\server\whatsapp-mcp.exe, tests it and packs whatsapp-pessoal.mcpb.
# Needs Go, GCC (MinGW) and Node.js on PATH.
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
# @(...) keeps $rest an array: Windows PowerShell 5.1 splats a lone string char by char.
function Run { $exe = $args[0]; $rest = @($args | Select-Object -Skip 1); & $exe @rest; if ($LASTEXITCODE) { throw "$exe failed with code $LASTEXITCODE" } }

$env:CGO_ENABLED = '1'
$version = git rev-parse --short HEAD
Run go build -trimpath -ldflags "-s -w -X main.Version=$version" -o claude-desktop/server/whatsapp-mcp.exe ./cmd/whatsapp-mcp
Run node claude-desktop/update-tools.js
Run node --test claude-desktop/test/bridge.test.js

$out = 'claude-desktop/dist'
New-Item -ItemType Directory -Force $out, "$out/pkg" | Out-Null
Copy-Item -Recurse -Force claude-desktop/manifest.json, claude-desktop/server, LICENSE "$out/pkg"
Run npx --yes '@anthropic-ai/mcpb' pack "$out/pkg" "$out/whatsapp-pessoal.mcpb"
