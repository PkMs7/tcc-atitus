# go-chat-connect-models-ai

Monólito simples para conversar com modelos de IA e medir traces no [Langfuse](https://langfuse.com).

- **Backend:** Go (OpenAI / ChatGPT, Gemini, Claude)
- **Frontend:** HTML/CSS/JS servido pelo próprio Go
- **Observabilidade:** envio de traces e generations para o Langfuse (latência, tokens, modelo)

## Setup

1. Copie as variáveis de ambiente:

```powershell
Copy-Item .env.example .env
```

2. Preencha no `.env`:

| Provedor | Variáveis |
|---|---|
| ChatGPT / OpenAI | `OPENAI_API_KEY`, `OPENAI_BASE_URL`, `OPENAI_MODEL` |
| Gemini | `GEMINI_API_KEY`, `GEMINI_BASE_URL`, `GEMINI_MODEL` |
| Claude / Claude Code | `ANTHROPIC_API_KEY` (ou `CLAUDE_CODE_OAUTH_TOKEN`), `ANTHROPIC_BASE_URL`, `ANTHROPIC_MODEL` |
| Langfuse | `LANGFUSE_PUBLIC_KEY`, `LANGFUSE_SECRET_KEY`, `LANGFUSE_BASE_URL` |

3. Rode o backend (serve a UI em `http://localhost:8080`):

```powershell
cd backend
go run .
```

## API

- `GET /api/health` — status e provedores configurados
- `GET /api/providers` — lista de provedores e modelos padrão
- `POST /api/chat` — envia mensagens

```json
{
  "provider": "openai",
  "model": "gpt-4o-mini",
  "sessionId": "bench-1",
  "messages": [{ "role": "user", "content": "Olá" }]
}
```

`provider` aceita: `openai`, `gemini`, `anthropic`.

Cada chamada cria um **trace** + **generation** no Langfuse (quando as chaves estão preenchidas), prontos para comparar latência, tokens e qualidade entre modelos.
