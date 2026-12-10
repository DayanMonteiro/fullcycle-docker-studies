# 06 — Builds avançados com Buildx

Full Cycle 4.0 | Docker na prática | 02.01.06 | 10/12/2026

## Parte I — Resumo oficial (síntese fiel)

A organização abaixo segue os seis tópicos do resumo fornecido. As ressalvas técnicas estão na Parte II; os comandos de remoção de contexto são referências do material, não recomendações para execução.

### 1. Introdução ao Docker Buildx

O material apresenta Buildx como extensão de docker build para builds multiplataforma (amd64, arm64), ambientes isolados, emulação QEMU, cache avançado e Docker-in-Docker. A descrição de Docker-in-Docker precisa da ressalva da Parte II.

### 2. Conceitos fundamentais

Builder é o ambiente local ou remoto que executa builds; contexto determina o endpoint Docker usado pela CLI. O driver docker utiliza o daemon principal; docker-container cria um ambiente separado com cache e configurações próprias. O resumo associa esse ambiente a um daemon Docker interno e à configuração automática de QEMU. Consulte as correções antes de generalizar essas afirmações. QEMU (Quick Emulator) permite executar programas de outra arquitetura.

### 3. Criando e gerenciando builders

```bash
docker buildx create --name meu-builder --driver docker-container --use
docker buildx inspect --bootstrap
docker buildx ls
docker buildx use meu-builder
docker buildx rm meu-builder
```

O resumo explica nome, driver, seleção e inicialização do builder. Para builders associados a contextos, apresenta a mensagem de erro `context builder cannot be removed` e sugere `docker context rm desktop-linux`. Não execute essa remoção no ambiente atual: veja Parte II.

### 4. Executando builds multiplataforma

O exemplo oficial utiliza QEMU e o driver docker-container para construir amd64 e arm64. O resumo descreve limitações do driver docker e apresenta push como necessário; essas afirmações dependem do ambiente e do exporter.

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t meu-repositorio/minha-imagem:latest --push .
```

### 5. Gerenciamento de cache

Cache local usa um diretório; cache remoto em registry permite compartilhar resultados entre máquinas. A limpeza pode ser ampla ou filtrada por tempo.

```bash
docker buildx build --cache-to type=local,dest=./cache --cache-from type=local,src=./cache -t minha-imagem .
docker buildx build \
  --cache-to type=registry,ref=meu-repositorio/minha-imagem:cache,mode=max \
  --cache-from type=registry,ref=meu-repositorio/minha-imagem:cache \
  -t minha-imagem .
docker buildx prune -a
docker buildx prune --filter=until=24h
```

### 6. Exemplos práticos passo a passo

O primeiro exemplo cria, inicializa e lista um builder. O segundo constrói uma aplicação Go com multi-stage e scratch e publica duas arquiteturas. O terceiro lista builders e contextos e demonstra a remoção de contexto e builder (operação que exige cuidado).

```dockerfile
FROM golang:latest AS builder
LABEL maintainer="Wesley Willians"
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o server main.go
# Final stage
FROM scratch
USER 1001
COPY --from=builder /app/server /server
ENTRYPOINT ["./server"]
```

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t meu-repositorio/minha-aplicacao-go:latest --push .
docker buildx ls
docker context ls
# Official example only; do not remove an active context.
docker context rm meu-contexto
docker buildx rm meu-builder
```

## Parte II — Ressalvas técnicas do mentor

- docker-container executa buildkitd em um container, não um dockerd interno. Não confundir com Docker-in-Docker.
- Docker Desktop normalmente disponibiliza emulação; bootstrap inicia o builder, mas não garante instalação universal de QEMU. Alternativas: nós nativos e cross-compilation.
- O driver docker pode suportar builds multiplataforma com image store containerd e configuração adequada. Push não é obrigatório: exporters OCI e image stores compatíveis são alternativas.
- Flags longas usam dois hífens: --name, --driver, --use, --bootstrap, --platform, --push, --cache-to, --cache-from.
- Não remover desktop-linux para trocar de builder. Use docker buildx use desktop-linux. Remover contexto é uma operação distinta e pode interromper o fluxo de trabalho.
- prune --all inclui registros internos/frontend elegíveis; registros em uso são preservados. Não remove o diretório de cache exportado.
- LABEL no estágio builder não passa automaticamente para scratch. Prefira ENTRYPOINT ["/server"] e versões base fixadas; latest é mutável.

## Parte III — Laboratório e complementos

### 1. BuildKit, Buildx e drivers

Buildx é a interface de construção; BuildKit resolve o grafo de dependências, executa etapas, reutiliza cache e exporta resultados. docker build moderno também usa BuildKit. Drivers: docker (integrado), docker-container (dedicado), kubernetes (pods), remote (BuildKit externo).

```mermaid
flowchart TD
 A[Docker CLI] --> B[Buildx]
 B --> C[BuildKit integrado]
 B --> D[BuildKit dedicado]
 C --> E[Cache próprio]
 D --> F[Cache próprio]
```

```bash
# Inspect the CLI and available builders
docker buildx version
docker context ls
docker context show
docker buildx ls
# Create and select a dedicated builder
docker buildx create --name mybuilder --driver docker-container
docker buildx use mybuilder
# Alternative: create and select in one command
# docker buildx create --name mybuilder --driver docker-container --use
docker buildx inspect --bootstrap
docker buildx inspect mybuilder
docker ps --filter "name=buildx_buildkit"
# Select the Docker Desktop integrated builder
docker buildx use desktop-linux
```

No laboratório, mybuilder passou de inactive para running; bootstrap levou 9,9s, baixou moby/buildkit:buildx-stable-1 e criou buildx_buildkit_mybuilder0. BuildKit integrado v0.35.1 e dedicado v0.35.2. Plataformas anunciadas: amd64 (incluindo v2/v3), arm64, riscv64, ppc64le, s390x, 386, arm/v7 e arm/v6 (Linux). Snapshotter overlayfs, executor OCI. O cache é independente por builder. A política GC observada incluía regras de 48h e 1440h, limites de espaço e espaço livre; não são valores universais.

### 2. Builds multiplataforma e destinos

```mermaid
flowchart TD
 A[BuildKit] --> B[linux/amd64]
 A --> C[linux/arm64]
 B --> D[Image index]
 C --> D
 D --> E[Registry: push]
 A --> F[Local image store: load]
 A --> G[Build cache: no output]
```

```bash
# Build for two target platforms without exporting an image
docker buildx build --platform linux/amd64,linux/arm64 -t dm/docker-node-example:latest .
# Load a single-platform image into the local store
docker buildx build --platform linux/amd64 -t dm/docker-node-example:latest --load .
# Publish using the authorized Docker Hub namespace
docker login
docker buildx use mybuilder
docker buildx build --platform linux/amd64,linux/arm64 -t dayanms/docker-node-example:latest --push .
```

Sem exporter, o resultado permanece no cache do builder dedicado. --load carrega a imagem local; --push envia ao registry. O suporte a múltiplas plataformas no armazenamento local depende do image store. A combinação --load --push foi aceita na versão usada, mas o push inicial falhou por autorização. O login pelo navegador evita depender de uma senha conhecida; para CI/CD use token com escopo mínimo e secrets protegidos. Não registre códigos de dispositivo ou tokens.

Publicação Node.js confirmada: 24/24 etapas, 56,4s; envio de layers 46,5s (82,4% do tempo total), envio do manifest 4,6s, exportação de layers 4,1s. Tempos podem se sobrepor. Todas as etapas principais estavam em cache. Repositório: https://hub.docker.com/r/dayanms/docker-node-example.

### 3. Cache explícito

```mermaid
flowchart LR
 A[Builder A] -->|cache-to| B[Cache OCI externo]
 B -->|cache-from| C[Builder B]
```

```bash
# Export and import local cache from mynode_app
docker buildx build \
  --cache-to type=local,dest=../docker-cache \
  --cache-from type=local,src=../docker-cache \
  -t dayanms/docker-node-example:latest .
# Inspect the exported cache
ls -lah ../docker-cache
du -sh ../docker-cache
# Export a shared registry cache and publish the image
docker buildx build \
  --cache-to type=registry,ref=dayanms/docker-node-example:buildcache,mode=max \
  --cache-from type=registry,ref=dayanms/docker-node-example:buildcache \
  -t dayanms/docker-node-example:latest --push .
```

mode=min (padrão) exporta cache associado ao resultado final; mode=max inclui etapas intermediárias. Cache local OCI: index.json referencia blobs/sha256; oci-layout identifica o formato. O cache fica em 01-docker-in-practice/docker-cache, fora do contexto mynode_app. Pode crescer ao longo das exportações. Cache remoto deve ter referência distinta da imagem e controle de acesso; não copie segredos para layers.

Resultado observado: 18,2s, 14/14 etapas; exportação 6,3s. Importação ignorada por ausência de index.json na primeira execução. Warning de ausência de output é esperado quando apenas cache é desejado. Repetir o comando pode importar o cache, mas para provar reutilização externa use um builder novo, sem cache interno.

```mermaid
flowchart TD
 A[FROM node] --> B[apt-get: CACHED]
 B --> C[WORKDIR: CACHED]
 C --> D[COPY package files: CACHED]
 D --> E[npm install: CACHED]
 E --> F[COPY source: executado]
 F --> G[useradd: 0.2s]
 G --> H[chown: 10.7s]
```

O contexto cresceu de 233B para 295B; arquivos acidentais de redirecionamento foram encontrados depois. São uma causa plausível da invalidação de COPY, não uma prova exclusiva. O chown recursivo consumiu 10,7s. Alternativa: criar usuário antes da cópia e usar COPY --chown=mynode:mynode; revisar permissões das dependências. Corrigir /var/lib/apt/list/* para /var/lib/apt/lists/* e considerar --no-install-recommends. Preferir npm ci quando houver lockfile.

### 4. Limpeza e diagnóstico

```bash
# Inspect cache usage before deleting anything
docker buildx du --builder mybuilder
# Remove eligible unused records older than 24 hours
docker buildx prune --builder mybuilder --filter "until=24h"
# Remove all eligible unused records, including internal ones
docker buildx prune --builder mybuilder --all
# Stop the dedicated builder without deleting its state
docker buildx stop mybuilder
# Remove the dedicated builder only when no longer needed
# docker buildx rm mybuilder
```

Prune pode aumentar o tempo do próximo build; não remove imagens publicadas nem cache externo. Remover builder dedicado normalmente remove seu estado; --keep-state é opção para driver docker-container. Verifique o destino antes de apagar cache externo; não execute limpeza destrutiva sem necessidade.

### 5. Tags, manifests e digests

```mermaid
flowchart TD
 T[latest: tag mutável] --> I[Index digest]
 I --> A[Manifest AMD64]
 I --> B[Manifest ARM64]
 I --> P[Atestações]
 A --> C[Config AMD64]
 A --> L[Layers AMD64]
 B --> D[Config ARM64]
 B --> M[Layers ARM64]
```

Index referencia manifests de plataforma e possivelmente atestações. Cada manifest referencia diretamente config e layers. Digest SHA-256 identifica conteúdo; tag é referência mutável. Um índice pode existir mesmo para uma única plataforma, devido a atestações. O Docker seleciona a variante compatível no pull. Digests favorecem rastreabilidade e rollback, mas precisam de política de atualização de segurança.

Digests observados na publicação Node: índice 29a4c22c0f449d10dc43259e469c578c098ccce31042b8c0a9638eda658c2a6d; manifests 13dcb60500e8a804c5c50197d3998bf9a4c77cd7b367b39c1b56a16237080c71 e 49dd6dbd827733553b8741acf41a8417959eb0175f5829d95c0d32551b0de7d6. Configs 5ad2af1a... e 4f778886...; a associação exata por arquitetura deve ser verificada no índice remoto, pois o log paralelo não a comprova sozinho.

```bash
# Inspect remote index and raw JSON
docker buildx imagetools inspect dayanms/docker-node-example:latest
docker buildx imagetools inspect --raw dayanms/docker-node-example:latest
# Pull the exact published index
docker pull dayanms/docker-node-example@sha256:29a4c22c0f449d10dc43259e469c578c098ccce31042b8c0a9638eda658c2a6d
```

### 6. Aplicação Go e comparação

```dockerfile
# Compile a static Go executable in the build stage
FROM golang:latest AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o server main.go
# Keep only the executable in the runtime image
FROM scratch
USER 1001
COPY --from=builder /app/server /server
ENTRYPOINT ["/server"]
```

```bash
# Retag the existing image without rebuilding
docker tag dayamns/docker-golang-example:latest dayanms/docker-golang-example:latest
docker images
# Remove the incorrect reference after checking the correct one
docker rmi dayamns/docker-golang-example:latest
docker run --rm -p 8080:8080 dayanms/docker-golang-example:latest
# In a second terminal
curl http://localhost:8080
# Publish the local image
docker push dayanms/docker-golang-example:latest
# Alternatively, publish a multi-platform build
docker buildx build --platform linux/amd64,linux/arm64 -t dayanms/docker-golang-example:latest --push .
docker buildx imagetools inspect dayanms/docker-golang-example:latest
```

Build Go confirmado em 9,9s, compilação 8,1s. Tag criada com erro dayamns; run solicitou dayanms/docker-golang-exemple. Retag resolve sem duplicar layers. Execução e publicação Go não confirmadas.

Node: 2,09 GB disk usage, 513 MB content size. Go: 8,4 MB disk usage, 2,53 MB content size. Diferença aproximada 249x e 99,60% menor disk usage no exemplo Go. Não é benchmark de linguagens: estratégias e aplicações diferem; disk usage pode incluir conteúdo compartilhado e múltiplas variantes. Scratch não contém shell, certificados ou ferramentas por padrão.

### 7. Erros e soluções do laboratório

- Espaço após vírgula em --platform: use linux/amd64,linux/arm64 sem espaço.
- Build sem output: cache não equivale a imagem local; use --load ou --push conforme objetivo.
- insufficient_scope / push access denied: namespace dm não autorizado; usar dayanms e login correto.
- repository name must be lowercase: não copiar placeholder em maiúsculas.
- docker buildx use default falhou no contexto desktop-linux; selecionar desktop-linux sem remover contexto.
- http2 pipe file already closed apareceu durante build integrado; não foi o erro fatal, que era autorização.
- Redirecionamento > criou arquivos --cache-to e --cache-from; usar barra invertida para continuação Bash e src=, não src-.
- Bracketed paste [200~cd: digitar comando novamente; cd ../.. a partir de mynode_app.
- rm com caminho relativo à raiz falhou dentro de mynode_app; navegar primeiro à raiz ou usar nomes locais.
- Imagem Go não encontrada: corrigir namespace e grafia com docker tag.

### 8. Git e ambientes

```gitignore
# Generated Docker BuildKit cache
docker-cache/
.buildx-cache/
.docker-cache/
```

```bash
# From mynode_app, navigate to the repository root
cd ../..
pwd
# Remove accidental redirection files only
rm -f -- 01-docker-in-practice/mynode_app/--cache-from 01-docker-in-practice/mynode_app/--cache-to
git status --short
git check-ignore -v 01-docker-in-practice/docker-cache/index.json
git add .gitignore
git diff --cached
git commit -m "chore(git): ignore Docker BuildKit cache and generated artifacts"
git push
```

Regra docker-cache/ confirmada pelo Git. Commit/push não confirmados. .gitignore não exclui arquivos do contexto Docker nem deixa de rastrear arquivos já versionados; .dockerignore controla o contexto. Preservar regras existentes de Node, Go, Python, logs e secrets. Commit independente para Dockerfile Go.

Git Bash e Linux usam barra invertida para continuação; PowerShell usa crase ou linha única. Comandos Docker de builder, cache e registry em linha única são iguais nos três shells. Exemplo PowerShell:

```powershell
# Export and import local cache
docker buildx build --cache-to type=local,dest=../docker-cache --cache-from type=local,src=../docker-cache -t dayanms/docker-node-example:latest .
Get-ChildItem ../docker-cache
curl.exe http://localhost:8080
# From repository root, remove accidental files if present
Remove-Item -LiteralPath '01-docker-in-practice/mynode_app/--cache-from','01-docker-in-practice/mynode_app/--cache-to' -ErrorAction SilentlyContinue
```

No Git Bash, caminhos absolutos Linux em argumentos de mounts podem sofrer conversão MSYS; quando necessário use MSYS_NO_PATHCONV=1 e caminhos host adequados. Não é necessário para os comandos de cache relativo apresentados.

### 9. Aplicação profissional e avaliação

Em CI/CD, exportar cache para registry permite reutilização entre runners descartáveis; publicar por commit/tag de versão e registrar digest torna deploys rastreáveis. Em Kubernetes/GitOps, fixar digest do índice preserva seleção de plataforma. Para Go, cross-compilation com TARGETOS/TARGETARCH pode evitar emulação de compilação; para Node, dependências nativas exigem atenção à arquitetura.

Exercícios propostos (pendentes): criar builder novo e importar cache local; medir cache antes/depois de prune filtrado; inspecionar índice Node e distinguir atestações; fazer pull por digest; corrigir tag Go, testar HTTP e publicar duas plataformas. Perguntas: por que build sem output não aparece em docker images? Por que tag não identifica conteúdo imutável? Qual diferença entre buildkitd e dockerd? Por que COPY invalida etapas seguintes? Qual cache prune remove?

### 10. Registro de progresso

Módulo 02.01.06: 7/7 conteúdos confirmados em 10/12/2026, 57min42s. Aulas: introdução 07:42; builder 09:16; multiplataforma 11:41; cache explícito 08:22; remoção 06:30; Docker Hub e Index Digest 14:11; resumo sem duração. Nenhum objetivo explicitamente confirmado. Evidências: builder criado, build e push Node multiplataforma, cache exportado, build Go, gitignore validado. Pendentes: importação externa, prune, inspeção remota, pull por digest, execução/publicação Go, avaliação teórica. Total registrado: 49 conteúdos, 7h06min56s, 59/69 questões (85,51%) anteriores ao módulo; não representa domínio do módulo 06.

### Referências complementares

- https://docs.docker.com/build/builders/
- https://docs.docker.com/build/builders/drivers/docker-container/
- https://docs.docker.com/build/building/multi-platform/
- https://docs.docker.com/build/cache/backends/
- https://docs.docker.com/reference/cli/docker/buildx/prune/
- https://docs.docker.com/reference/cli/docker/buildx/imagetools/inspect/
- https://docs.docker.com/reference/cli/docker/login/
- https://github.com/opencontainers/image-spec

Fonte principal: resumo do capítulo fornecido pelo aluno e registros do laboratório nesta conversa. Referências externas sugeridas para consulta, não verificadas em tempo real.
