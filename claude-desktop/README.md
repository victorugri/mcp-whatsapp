# WhatsApp no Claude Desktop e no Claude Code (Windows)

## Claude Desktop

1. Baixe `whatsapp-pessoal.mcpb` em Releases (ou em Actions > última execução > Artifacts).
2. No Claude Desktop, abra Configurações > Extensões e arraste o arquivo para a janela.
3. Peça ao Claude: "conecte meu WhatsApp". A página com o QR abre no navegador.
4. No celular: WhatsApp > Aparelhos conectados > Conectar um aparelho.

## Claude Code

Precisa de Go, GCC (MinGW) e Node.js. Na raiz do repositório:

```powershell
powershell -ExecutionPolicy Bypass -File claude-desktop\build.ps1
claude mcp add --scope user whatsapp -- node "$PWD\claude-desktop\server\index.js"
```

Os dois podem ficar abertos juntos: usam a mesma conexão e o mesmo histórico.

## Onde ficam os dados

Em `%USERPROFILE%\.whatsapp-claude`: sessão e mensagens em `store`, anexos para enviar em `arquivos`
e o registro em `servidor.log`. Para desconectar, remova o aparelho no celular e apague a pasta.
