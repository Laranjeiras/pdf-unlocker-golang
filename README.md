# pdf.decrypt

API REST em Go para decriptação de PDFs com proteção nativa (RC4/AES spec PDF 1.4–1.7), com frontend HTML single-file embarcado no binário.

---

## Stack

| Camada | Tecnologia |
|--------|-----------|
| API | Go 1.22 + Gin |
| Decriptação PDF | pdfcpu v0.9.1 |
| Frontend | HTML5 + CSS3 + Vanilla JS (embarcado via `//go:embed`) |
| Algoritmos suportados | RC4 40/128-bit, AES 128/256-bit (spec PDF) |
| Runtime Docker | alpine:3.20 (~15 MB) |

---

## Estrutura

```
pdf-decrypt/
├── main.go            # API REST + embed do frontend
├── inspect.go         # CLI de diagnóstico (//go:build ignore)
├── index.html         # Frontend embarcado no binário
├── go.mod
├── go.sum
├── Dockerfile         # Multi-stage: golang:1.22-alpine → alpine:3.20
├── docker-compose.yml
└── .dockerignore
```

---

## Quickstart com Docker

```bash
git clone <repo>
cd pdf-decrypt
docker compose up --build
```

Acesse: `http://localhost:8080`

**Porta customizável:**

```bash
PORT=9090 docker compose up --build
# Acesse: http://localhost:9090
```

---

## Setup local (sem Docker)

```bash
# Instalar dependências
go mod tidy

# Rodar (porta padrão: 8080)
go run main.go

# Porta customizável
PORT=9090 go run main.go
```

Acesse: `http://localhost:8080`

---

## API

### `GET /`

Retorna o frontend (`index.html`) embarcado.

---

### `POST /upload`

Decripta um PDF protegido com senha nativa e retorna o arquivo decriptado.

**Content-Type:** `multipart/form-data`

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `file` | `file` | PDF encriptado |
| `password` | `string` | Senha de usuário ou owner |

**Respostas**

| Status | Descrição |
|--------|-----------|
| `200 OK` | PDF decriptado — `Content-Type: application/pdf` |
| `400 Bad Request` | `file` ou `password` ausentes |
| `401 Unauthorized` | Senha incorreta ou PDF não suportado |
| `500 Internal Server Error` | Falha de I/O |

**Exemplo cURL**

```bash
curl -X POST http://localhost:8080/upload \
  -F "file=@./documento.pdf" \
  -F "password=suasenha" \
  --output decrypted_documento.pdf
```

---

## Frontend

Single-file sem dependências externas (sem framework, sem bundler), embarcado no binário via `//go:embed index.html`.

**Funcionalidades**

- Drag & drop ou click-to-select com validação de `.pdf`
- Campo de senha com toggle show/hide
- Botão desabilitado até arquivo + senha preenchidos
- Estados de UI: `loading | error | success`
- Download automático do PDF decriptado via `Blob + createObjectURL`

A URL da API é relativa (`/upload`) — funciona em qualquer porta ou domínio sem ajuste.

---

## Detalhes de implementação

### Decriptação (`pdfcpu`)

PDFs com proteção nativa não são ciphertext puro — a criptografia é aplicada por stream/objeto internamente conforme o spec PDF. A lib `pdfcpu` interpreta a estrutura interna e suporta:

- PDF 1.4 → RC4 40/128-bit
- PDF 1.5–1.6 → AES 128-bit
- PDF 1.7 → AES 256-bit

A senha é testada como **user password** e **owner password** simultaneamente (`NewAESConfiguration(pw, pw, 256)`), cobrindo PDFs de corretoras e bancos que frequentemente usam owner password para restringir impressão/cópia.

### Arquivos temporários

O fluxo de decriptação usa dois arquivos temporários em `os.TempDir()`, removidos com `defer os.Remove(...)` ao fim de cada request.

### CORS

Middleware libera `Access-Control-Allow-Origin: *` e responde preflights `OPTIONS` com `204 No Content`.

---

## Dependências

```
github.com/gin-gonic/gin   v1.10.0
github.com/pdfcpu/pdfcpu   v0.9.1
```

---

## Limitações conhecidas

- PDFs com **certificado digital** (não senha) não são suportados
- Sem autenticação na API — não expor em rede pública sem proxy/auth layer
