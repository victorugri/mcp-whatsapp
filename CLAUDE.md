@AGENTS.md

# Este fork

Fork pessoal de `Sealjay/mcp-whatsapp`. O que é nosso fica em `claude-desktop/`, em
`.github/workflows/claude-desktop.yml`, em `cmd/whatsapp-mcp/device_identity*.go` e neste arquivo. Evite mudar arquivos do projeto
original: cada mudança lá pode virar conflito ao puxar atualizações.

- `claude-desktop/server/index.js`: ponte MCP (stdio) que liga o servidor, filtra as ferramentas e o desliga ao sair.
- `claude-desktop/server/tools.json`: ferramentas visíveis para o Claude. Gerado; mude com `node claude-desktop/update-tools.js +ferramenta -ferramenta`.
- `cmd/whatsapp-mcp/device_identity.go`: nome e ícone em "Dispositivos conectados", via `WHATSAPP_MCP_DEVICE_NAME` e `WHATSAPP_MCP_DEVICE_PLATFORM` (`DESKTOP`, `CHROME`…). Só valem ao parear de novo; o `index.js` define os valores.
- `internal/client/send.go` (`groupSendInfo`) e os testes `disappearing_timer_test.go` e `mentions_test.go`: mudança nossa no código original. O WhatsApp informa um grupo com mensagens temporárias desligadas como `IsEphemeral` com duração 0, e o original recusava o envio. Ao puxar atualizações, mantenha.
- `cmd/whatsapp-mcp/pair_event_log.go`: registra por que um pareamento não terminou (ex.: o WhatsApp pediu a chave de acesso). É chamado por uma linha nossa em `production_driver.go`, do original; mantenha ao puxar atualizações.
- `internal/client/sticker.go` (e `sticker_test.go`): mudança nossa no código original. O original recusa figurinha animada; aqui `send_file` com `as_sticker` aceita WebP animado de até 500 KiB e 10 segundos. Ao puxar atualizações, mantenha, com as descrições em `tools_send.go` e `tools.json`.
- `claude-desktop/build.ps1`: compila, testa e empacota no Windows. O GitHub Actions usa o mesmo script.

## Regras

- Os dados reais ficam em `~/.whatsapp-claude`, fora do repositório. Nunca copie, leia ou versione essa pasta: ela contém a sessão da conta.
- Testes usam sempre um banco temporário, nunca a conta real.
- Nunca repita um envio automaticamente: a mensagem pode ter chegado mesmo sem resposta.
- No Windows o `.exe` fica travado enquanto está em uso. Antes de compilar de novo, feche as sessões do Claude que usam o WhatsApp.
- Compile com `powershell -ExecutionPolicy Bypass -File claude-desktop\build.ps1`.
- Ao lançar versão, atualize `version` em `manifest.json` e crie a tag `desktop-vX.Y.Z`.

## Puxar atualizações do original

```sh
git remote add upstream https://github.com/Sealjay/mcp-whatsapp.git   # só na primeira vez
git fetch upstream
git merge upstream/main
```

Se o WhatsApp recusar a conexão com "Client outdated (405)" e o original ainda não tiver corrigido:
`go get go.mau.fi/whatsmeow@main && go mod tidy`.
