# 10 — Docker Init

Full Cycle 4.0 | Docker na prática | 02.01.10 | 12/12/2026

Material de estudo em português, com código em inglês. A numeração segue a plataforma; a grade PDF identifica Docker Init como 02.01.09. As seis videoaulas (53min09s) foram confirmadas; a leitura do resumo e a avaliação permanecem pendentes.

## Parte I — Resumo oficial da Full Cycle

Transcrição do resumo fornecido pelo aluno. Versões, comandos e exemplos históricos foram preservados. Consulte as ressalvas da Parte II antes de executar os exemplos.

## 1. **O que é o `docker init`**

O `docker init` é um comando introduzido para simplificar a criação de arquivos `Dockerfile` e `docker-compose.yml` em projetos que ainda não os possuem. Ele analisa o código-fonte do seu projeto e gera automaticamente templates otimizados, facilitando o processo de containerização de aplicações.

**Principais benefícios:**

- **Automação:** Gera arquivos de configuração Docker automaticamente.
- **Boas práticas:** Os templates seguem as melhores práticas recomendadas pela Docker.
- **Otimizações:** Inclui otimizações de cache e suporte a builds multiplataforma.
- **Flexibilidade:** Suporta várias linguagens e permite personalização posterior.

**Como usar:**

Basta navegar até o diretório do seu projeto e executar:

```
docker init

```

O comando irá interagir com você para coletar informações sobre o projeto e, em seguida, gerar os arquivos necessários.

## 2. **Projeto Go com `docker init`**

Vamos criar um projeto simples em Go e usar o `docker init` para gerar os arquivos de configuração.

### **Passo a Passo:**

1. **Crie um diretório para o projeto e navegue até ele:**
   ```
    mkdir my-go-app
    cd my-go-app

   ```
2. **Inicie um módulo Go:**
   ```
    go mod init my-go-app

   ```
3. **Crie um arquivo `main.go`:**
   ```
    package main

    import (
        "fmt"
        "net/http"
    )

    func handler(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello, Docker!")
    }

    func main() {
        http.HandleFunc("/", handler)
        http.ListenAndServe(":8080", nil)
    }

   ```
4. **Execute `docker init`:**
   ```
    docker init

   ```
   **Durante a interação:**
   - **Select the application platform:** Go
   - **Name of the service:** server (padrão)
   - **Which port does your server application listen on?:** 8080
   - **Would you like to include Compose files?:** Yes
   - **Which version of Go do you want to use?:** (padrão ou escolha a versão desejada)

### **Análise detalhada do Dockerfile Go**

Vamos analisar o `Dockerfile` gerado linha por linha.

```
# syntax=docker/dockerfile:1

```

- **Linha 1:** Define a sintaxe da linguagem de Dockerfile a ser usada. Especifica que usaremos os recursos da versão 1 do Dockerfile, permitindo usar recursos mais avançados como `RUN --mount`.

```
ARG GO_VERSION=1.23.1
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS build
WORKDIR /src

```

- **`ARG GO_VERSION=1.23.1`:** Define uma variável de build `GO_VERSION` com a versão do Go a ser usada.
- **`FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS build`:** Especifica a imagem base, permitindo builds multiplataforma com `-platform`. Usa a variável `GO_VERSION` para selecionar a versão do Go.
- **`WORKDIR /src`:** Define o diretório de trabalho dentro do container.

```
RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download -x

```

- **`RUN --mount=type=cache,target=/go/pkg/mod/`:** Utiliza um cache para o diretório de módulos do Go, acelerando builds subsequentes.
- **`-mount=type=bind,source=go.mod,target=go.mod`:** Faz um bind mount do arquivo `go.mod` para evitar copiá-lo para o container, aproveitando o cache.
- **`go mod download -x`:** Baixa as dependências definidas em `go.mod`.

```
ARG TARGETARCH

```

- **`ARG TARGETARCH`:** Recebe a arquitetura alvo do build (por exemplo, `amd64`, `arm64`), permitindo builds multiplataforma.

```
RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,target=. \
    CGO_ENABLED=0 GOARCH=$TARGETARCH go build -o /bin/server ./cmd/server

```

- **`-mount=type=cache,target=/go/pkg/mod/`:** Reutiliza o cache dos módulos Go durante o build.
- **`-mount=type=bind,target=.`:** Faz um bind mount do diretório atual, evitando copiar o código para o container.
- **`CGO_ENABLED=0 GOARCH=$TARGETARCH go build -o /bin/server ./cmd/server`:** Compila o binário Go para a arquitetura alvo, desabilitando CGO para builds estáticos.

```
FROM alpine:latest AS final

```

- **`FROM alpine:latest AS final`:** Inicia uma nova etapa de build chamada `final`, usando a imagem mínima `alpine`.

```
RUN --mount=type=cache,target=/var/cache/apk \
    apk --update add \
        ca-certificates \
        tzdata \
        && \
        update-ca-certificates

```

- **`-mount=type=cache,target=/var/cache/apk`:** Utiliza cache para os pacotes APK, acelerando builds futuros.
- **`apk --update add ...`:** Instala certificados raiz e dados de fuso horário necessários.

```
ARG UID=10001
RUN adduser \
    --disabled-password \
    --gecos "" \
    --home "/nonexistent" \
    --shell "/sbin/nologin" \
    --no-create-home \
    --uid "${UID}" \
    appuser
USER appuser

```

- Cria um usuário não privilegiado `appuser` com UID 10001 para executar o aplicativo, seguindo boas práticas de segurança.

```
COPY --from=build /bin/server /bin/

```

- Copia o binário compilado da etapa `build` para a imagem final.

```
EXPOSE 8080
ENTRYPOINT [ "/bin/server" ]

```

- **`EXPOSE 8080`:** Documenta que o container expõe a porta 8080.
- **`ENTRYPOINT [ "/bin/server" ]`:** Define o executável que será iniciado quando o container for executado.

### **Análise do `compose.yaml` Go**

```
services:
  server:
    build:
      context: .
      target: final
    ports:
      - 8080:8080

```

- **`services`:** Define os serviços que compõem a aplicação.
- **`server`:** Nome do serviço principal.
- **`build`:**
  - **`context: .`:** Define o diretório atual como contexto de build.
  - **`target: final`:** Especifica que o alvo do build é o estágio `final` do Dockerfile (multi-stage build).
- **`ports`:**
  - **`8080:8080`:** Mapeia a porta 8080 do host para a porta 8080 do container.

## 3. **Projeto Node.js com `docker init`**

Agora, vamos criar um projeto simples em Node.js e usar o `docker init`.

### **Passo a Passo:**

1. **Crie um diretório para o projeto e navegue até ele:**
   ```
    mkdir my-node-app
    cd my-node-app

   ```
2. **Inicie um projeto Node.js:**
   ```
    npm init -y

   ```
3. **Instale dependências necessárias (exemplo: express):**
   ```
    npm install express

   ```
4. **Crie um arquivo `index.js`:**
   ```
    const express = require('express');
    const app = express();

    app.get('/', (req, res) => {
      res.send('Hello, Docker!');
    });

    app.listen(3000, () => {
      console.log('App listening on port 3000');
    });

   ```
   - **Importante:** O `node_modules` está no `.dockerignore` para não ser copiado para o contexto de build, garantindo que as dependências sejam instaladas dentro do container.
5. **Execute `docker init`:**
   ```
    docker init

   ```
   **Durante a interação:**
   - **Select the application platform:** Node.js
   - **Name of the service:** server (padrão)
   - **Which port does your server application listen on?:** 3000
   - **Would you like to include Compose files?:** Yes
   - **Which version of Node.js do you want to use?:** (padrão ou escolha a versão desejada)

### **Análise detalhada do Dockerfile Node.js**

```
# syntax=docker/dockerfile:1

```

- **Linha 1:** Define a sintaxe da linguagem de Dockerfile versão 1.

```
ARG NODE_VERSION=21.1.0

FROM node:${NODE_VERSION}-alpine

```

- **`ARG NODE_VERSION=21.1.0`:** Define a versão do Node.js a ser usada.
- **`FROM node:${NODE_VERSION}-alpine`:** Usa a imagem base do Node.js na versão especificada, baseada no Alpine Linux para uma imagem leve.

```
ENV NODE_ENV production

WORKDIR /usr/src/app

```

- **`ENV NODE_ENV production`:** Define a variável de ambiente `NODE_ENV` como `production`.
- **`WORKDIR /usr/src/app`:** Define o diretório de trabalho.

```
RUN --mount=type=bind,source=package.json,target=package.json \
    --mount=type=bind,source=package-lock.json,target=package-lock.json \
    --mount=type=cache,target=/root/.npm \
    npm ci --omit=dev

```

- **`-mount=type=bind,source=package.json,target=package.json`:** Faz bind mount do `package.json`.
- **`-mount=type=bind,source=package-lock.json,target=package-lock.json`:** Faz bind mount do `package-lock.json`.
- **`-mount=type=cache,target=/root/.npm`:** Utiliza cache para o diretório do NPM, acelerando builds futuros.
- **`npm ci --omit=dev`:** Instala as dependências de produção, garantindo builds reprodutíveis.

```
USER node

```

- Executa o restante das instruções como o usuário não privilegiado `node`.

```
COPY . .

```

- Copia o código da aplicação para o container. Como `node_modules` está no `.dockerignore`, essa pasta não será copiada, evitando conflitos.

```
EXPOSE 3000

CMD node index.js

```

- **`EXPOSE 3000`:** Documenta que o container expõe a porta 3000.
- **`CMD node index.js`:** Comando que será executado quando o container iniciar.

### **Análise do `compose.yaml` Node.js**

```
services:
  server:
    build:
      context: .
    environment:
      NODE_ENV: production
    ports:
      - 3000:3000

```

- **`services`:** Define os serviços.
- **`server`:** Nome do serviço.
- **`build`:**
  - **`context: .`:** Usa o diretório atual como contexto de build.
- **`environment`:**
  - **`NODE_ENV: production`:** Define variável de ambiente.
- **`ports`:**
  - **`3000:3000`:** Mapeia a porta 3000 do host para o container.

## 4. **Projeto de Propósito Geral com `docker init`**

Vamos criar um projeto sem especificar uma linguagem, para ver como o `docker init` lida com ele.

### **Passo a Passo:**

1. **Execute `docker init`:**
   ```
    docker init

   ```
   **Durante a interação:**
   - **Select the application platform:** Other
   - **Name of the service:** (padrão)
   - **Would you like to include Compose files?:** Yes

### **Análise detalhada do Dockerfile Propósito Geral**

```
# syntax=docker/dockerfile:1

```

- Define a sintaxe da linguagem de Dockerfile versão 1.

```
FROM alpine:latest as base

```

- **`FROM alpine:latest as base`:** Usa a imagem `alpine` como base para as etapas seguintes.

```
FROM base as build
RUN echo -e '#!/bin/sh\n\
echo Hello world from $(whoami)! In order to get your application running in a container, take a look at the comments in the Dockerfile to get started.'\
> /bin/hello.sh
RUN chmod +x /bin/hello.sh

```

- **`FROM base as build`:** Inicia a etapa de build.
- Cria um script `hello.sh` que imprime uma mensagem.
- **`chmod +x /bin/hello.sh`:** Torna o script executável.

```
FROM base AS final

ARG UID=10001
RUN adduser \
    --disabled-password \
    --gecos "" \
    --home "/nonexistent" \
    --shell "/sbin/nologin" \
    --no-create-home \
    --uid "${UID}" \
    appuser
USER appuser

COPY --from=build /bin/hello.sh /bin/

ENTRYPOINT [ "/bin/hello.sh" ]

```

- Inicia a etapa final usando a imagem `base`.
- Cria um usuário não privilegiado `appuser`.
- Copia o script `hello.sh` da etapa de build.
- Define o comando de entrada para executar o script.

## 5. **Entendendo o Uso de Secrets no `docker-compose.yml`**

Nos exemplos dos arquivos `compose.yaml`, há uma seção comentada que demonstra como adicionar um banco de dados PostgreSQL com uso de secrets.

### **Seção de Exemplo no `compose.yaml`:**

```
services:
  server:
    # ... (configurações do serviço)
    depends_on:
      db:
        condition: service_healthy
  db:
    image: postgres
    restart: always
    user: postgres
    secrets:
      - db-password
    volumes:
      - db-data:/var/lib/postgresql/data
    environment:
      - POSTGRES_DB=example
      - POSTGRES_PASSWORD_FILE=/run/secrets/db-password
    expose:
      - 5432
    healthcheck:
      test: [ "CMD", "pg_isready" ]
      interval: 10s
      timeout: 5s
      retries: 5
volumes:
  db-data:
secrets:
  db-password:
    file: db/password.txt

```

### **Análise e Explicação:**

- **`secrets`:** Define um secret chamado `db-password` que será carregado a partir do arquivo `db/password.txt`.
- **`db`:** Serviço do PostgreSQL.
  - **`secrets`:** O serviço usa o secret `db-password`.
  - **`environment`:**
    - **`POSTGRES_PASSWORD_FILE=/run/secrets/db-password`:** Informa ao PostgreSQL para usar o arquivo de secret para obter a senha.
- **`depends_on`:** O serviço `server` depende do `db` e aguarda até que ele esteja saudável.

### **Uso de Secrets no Docker Compose:**

- **No Docker Swarm:**
  - **Secrets** são armazenados de forma segura e distribuídos para os nós do Swarm.
  - **Segurança:** Os secrets são criptografados e gerenciados pelo Swarm, garantindo que apenas serviços autorizados tenham acesso.
- **No Docker Compose (Standalone):**
  - **Limitações:** O uso de `secrets` no Docker Compose tradicional não fornece o mesmo nível de segurança que no Swarm.
  - **Implementação:** Os secrets são montados como arquivos simples no container, sem criptografia adicional.
  - **Finalidade:** Facilita a gestão de credenciais em ambiente de desenvolvimento, mas não deve ser considerado seguro para produção.

### **Segurança e Criptografia de Secrets:**

- **Docker Swarm:**
  - **Criptografia:** Secrets são criptografados em trânsito e em repouso.
  - **Protocolos:** Usa TLS para comunicação segura entre nós.
  - **Armazenamento:** Mantidos no Raft log do Swarm, que é criptografado.
  - **Acesso Controlado:** Apenas serviços que declaram necessidade podem acessar os secrets.
- **Docker Compose (Standalone):**
  - **Sem Criptografia Avançada:** Os secrets são montados como arquivos nos containers.
  - **Recomendação:** Não é recomendado para armazenar informações sensíveis em produção.


## Parte II — Complementos e revisão técnica do mentor

### 6. Fluxo de trabalho e arquivos gerados

Docker Init é um gerador interativo de configurações, não um gerenciador de dependências nem garantia de segurança. Execute no diretório da aplicação, não na raiz do repositório de estudos. Revise os quatro arquivos: Dockerfile (imagem), compose.yaml (serviços), .dockerignore (contexto de build), README.Docker.md (instruções). As perguntas variam conforme a versão e a plataforma. Se houver arquivos existentes, confirme a sobrescrita apenas após preservar suas alterações.

```mermaid
flowchart TD
 A[Existing application] --> B[docker init]
 B --> C[Dockerfile and Compose]
 C --> D[Review and adapt]
 D --> E[Build and run]
 E --> F[HTTP validation]
```

### 7. Registro real dos projetos

Go: diretório `01-docker-in-practice/docker-init/go`, Git Bash UCRT64, versão 1.27.4, pacote principal `.\cmd\server`, porta 8080. Os quatro arquivos foram gerados. O build terminou em 28,3 s, 21/21 etapas, imagem `go-server:latest`, rede `go_default` e container `go-server-1` criado. O log não comprova resposta HTTP.

```bash
# Generate configuration in the application directory.
docker init
# Build and start the services in the foreground.
docker compose up --build
# Run in a second terminal from the same directory.
docker compose ps
curl http://localhost:8080
# Stop and remove project containers and networks.
docker compose down
```

Node: versão 26.14.0, npm, comando `node index.js`, Express, porta padrão 3000, variáveis PORT e MESSAGE. O prompt rejeitou a resposta vazia com `Value is required`. A solução indicada foi informar 3000, conforme `const port = process.env.PORT || 3000;`. A finalização do assistente, instalação, build e resposta HTTP não foram confirmados. A sobrescrita dos quatro arquivos foi autorizada no prompt; revisar `git diff`.

```bash
# Initialize only if package.json does not exist.
npm init -y
# Install the application dependency and create/update the lockfile.
npm install express
docker init
docker compose up --build
# In another terminal:
curl http://localhost:3000
```

No PowerShell use `curl.exe http://localhost:3000` (ou 8080 para Go). Os demais comandos Docker e npm acima funcionam também no Linux Bash e PowerShell. Em Git Bash, caminhos absolutos Linux em argumentos de comandos Docker podem sofrer conversão MSYS; use `MSYS_NO_PATHCONV=1` quando necessário. Não é necessário para os comandos acima.

### 8. Dockerfile avançado: build e runtime

```mermaid
flowchart TD
 A[Go source and go.mod] --> B[Build stage: golang]
 C[BuildKit module cache] --> B
 B --> D[Compiled binary]
 D --> E[Final stage: Alpine]
 E --> F[Non-root application container]
```

`# syntax=docker/dockerfile:1` seleciona o frontend Dockerfile estável da série 1. `BUILDPLATFORM` identifica a plataforma do builder; `TARGETARCH` identifica a arquitetura alvo. O ARG automático precisa ser redeclarado no estágio para uso em RUN. `CGO_ENABLED=0` desabilita CGO; não é garantia universal de compatibilidade estática. Para múltiplos sistemas operacionais também considere TARGETOS. O exemplo oficial cria main.go na raiz, mas compila ./cmd/server: organize o arquivo em cmd/server/main.go ou altere o alvo para `.`. Se houver go.sum, considere montá-lo também no download de módulos.

```dockerfile
# Reuse downloaded Go modules across builds.
RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download -x
```

O bind mount de build usa o contexto (ou outro estágio/contexto indicado), é somente leitura por padrão e existe apenas durante RUN. Não é um bind mount de runtime. O cache mount preserva arquivos entre execuções do builder, sujeito a limpeza; seu conteúdo não é incorporado automaticamente à camada. O resultado necessário deve ser escrito fora do mount, como /bin/server. O cache de camadas evita executar a etapa inteira; cache mount ajuda quando a etapa é invalidada. Não dependa da presença do cache para o build funcionar.

```mermaid
flowchart TD
 A[Dependency manifest changed] --> B[RUN cache miss]
 B --> C[Without cache mount]
 B --> D[With cache mount]
 C --> E[Download packages again]
 D --> F[Reuse cached packages and fetch missing ones]
```

`RUN --mount=type=secret` e `type=ssh` permitem acesso temporário durante build; não copie segredos para a imagem nem os imprima em logs. `docker run -v` e `volumes:` do Compose são montagens de runtime. Certificados CA permitem validar conexões TLS; tzdata fornece dados de fusos horários. Criar usuário e usar USER reduz privilégios; COPY não muda automaticamente o proprietário por causa de USER. Use COPY --chown quando a aplicação precisar de propriedade específica. EXPOSE documenta a porta, não a publica. ENTRYPOINT em formato exec evita um shell intermediário.

### 9. Node.js: melhorias sobre o exemplo oficial

A versão 21.1.0 é histórica; escolha uma versão suportada e compatível com o projeto. A versão 26.14.0 foi a selecionada pelo aluno, não uma recomendação de produção. Prefira `ENV NODE_ENV=production` e `CMD ["node", "index.js"]` (exec form). npm ci exige lockfile consistente; --omit=dev exclui dependências de desenvolvimento da instalação em disco. Para Next.js ou TypeScript, pode ser necessário um estágio de build com dependências de desenvolvimento e outro de runtime. Alpine usa musl; valide dependências nativas. Fixe versões ou digests conforme a política de atualização, inclusive Alpine, evitando latest quando a reprodutibilidade for importante.

```dockerfile
# syntax=docker/dockerfile:1
ARG NODE_VERSION=22
FROM node:${NODE_VERSION}-alpine
ENV NODE_ENV=production
WORKDIR /usr/src/app
# Install locked production dependencies.
RUN --mount=type=bind,source=package.json,target=package.json \
    --mount=type=bind,source=package-lock.json,target=package-lock.json \
    --mount=type=cache,target=/root/.npm \
    npm ci --omit=dev
# Copy application files with explicit ownership.
COPY --chown=node:node . .
USER node
EXPOSE 3000
CMD ["node", "index.js"]
```

Exemplo complementar, não o arquivo efetivamente gerado pelo aluno. Excluir node_modules, .git e arquivos de credenciais do contexto. A aplicação deve escutar em uma interface acessível ao container, como 0.0.0.0. `8080:3000` significa host 8080 para container 3000; `3000:3000` usa a mesma porta nos dois lados. Para acesso apenas local, considere `127.0.0.1:3000:3000`.

### 10. Python — exemplo complementar (ausente no resumo oficial)

Crie um diretório python separado. Exemplo de API mínima para futuros serviços de IA; não representa exercício confirmado nem transcrição da aula.

```python
# app.py
from fastapi import FastAPI

app = FastAPI()

@app.get('/')
def health():
    return {'status': 'ok'}
```

```text
# requirements.txt (example; lock versions for reproducibility)
fastapi
uvicorn
```

```dockerfile
# syntax=docker/dockerfile:1
FROM python:3.12-slim
WORKDIR /app
COPY requirements.txt .
# Reuse downloaded Python packages.
RUN --mount=type=cache,target=/root/.cache/pip \
    pip install -r requirements.txt
RUN useradd --create-home appuser
COPY --chown=appuser:appuser app.py .
USER appuser
EXPOSE 8000
CMD ["uvicorn", "app:app", "--host", "0.0.0.0", "--port", "8000"]
```

```yaml
services:
  server:
    build: .
    ports:
      - "127.0.0.1:8000:8000"
```

Use docker init para explorar o template Python e compare com o exemplo manual. Exclua .venv, __pycache__, .git e .env do contexto. O exemplo não foi executado; fixe dependências para uso profissional.

### 11. Secrets e segurança: ressalvas ao resumo

Compose standalone monta secrets de arquivo nos serviços autorizados, normalmente em /run/secrets/<nome>. Não fornece automaticamente criptografia em repouso ou distribuição segura equivalente ao Swarm. Swarm usa TLS e Raft criptografado para seus secrets. A adequação do Compose à produção depende do modelo de ameaças, permissões, armazenamento e operação; não é correto afirmar que todo uso de secrets standalone em produção é necessariamente inseguro. Não versionar db/password.txt. POSTGRES_PASSWORD_FILE é suportado pela imagem oficial PostgreSQL; outras aplicações precisam implementar leitura de arquivo. O caminho de dados do PostgreSQL depende da versão da imagem (especialmente 18+); fixe a versão e confira o volume recomendado. O exemplo original usa postgres sem tag. Healthcheck pg_isready verifica disponibilidade do servidor, não a execução de consultas de negócio. depends_on não substitui retry da aplicação.

```mermaid
flowchart TD
 A[Host secret file] --> B[Compose secret mount]
 B --> C[PostgreSQL reads password file]
 C --> D[Healthcheck]
 D --> E[Application starts]
```

### 12. Checklist profissional e exercícios

- Revisar Dockerfile, contexto, versões, usuário, portas e segredos antes de executar.
- Validar YAML com `docker compose config -q`; evitar publicar a saída completa se contiver credenciais.
- Executar `docker compose up --build`, `docker compose ps`, `docker compose logs server` e testar HTTP.
- Comparar dois builds e observar etapas CACHED; alterar uma dependência e explicar a diferença entre cache de camada e cache mount.
- Comparar a imagem final Go com a imagem de compilação usando `docker image ls` e `docker image history go-server:latest`.
- Explicar por que o Docker Init não substitui npm init, go mod init ou pip.
- Revisar o diff antes de publicar: `git status`, `git diff`, `git diff --cached`.

Exercícios propostos, ainda não avaliados. Go: build e criação confirmados; HTTP pendente. Node: configuração iniciada; geração final, instalação e execução pendentes. Python: aula assistida, prática não confirmada. Nenhum objetivo de aprendizagem foi confirmado pelo aluno.

### 13. Referências complementares

- Docker Init: https://docs.docker.com/reference/cli/docker/init/
- Dockerfile reference: https://docs.docker.com/reference/dockerfile/
- Build cache: https://docs.docker.com/build/cache/optimize/
- Multi-platform builds: https://docs.docker.com/build/building/multi-platform/
- Compose secrets: https://docs.docker.com/compose/how-tos/use-secrets/
- Swarm secrets: https://docs.docker.com/engine/swarm/secrets/
- PostgreSQL image: https://hub.docker.com/_/postgres

Referências indicadas para consulta; não houve verificação online nesta elaboração. O resumo fornecido e os logs do aluno são as fontes primárias. O livro de arquitetura não foi utilizado para atribuir páginas sem confirmação de correspondência.
