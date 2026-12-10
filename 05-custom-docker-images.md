# 05 — Imagens personalizadas com Dockerfile

Full Cycle 4.0 · Docker na prática · 02.01.05

## Parte I — Resumo oficial do professor

Transcrição integral do arquivo fornecido. Consulte as erratas na Parte II antes de executar os exemplos.

## Resumo do capítulo



## 1. **Introdução ao Docker e Dockerfile**

O Docker é uma plataforma que permite empacotar, distribuir e executar aplicações em containers, garantindo que elas funcionem de maneira consistente em diferentes ambientes. Um **Dockerfile** é um script que contém uma série de instruções para construir uma imagem Docker. Ele define todos os componentes necessários para executar sua aplicação, desde a imagem base até as dependências e configurações.

## 2. **Estrutura Básica de um Dockerfile**

Vamos começar analisando o Dockerfile fornecido para a aplicação Node.js:

```
ARG NODE_VERSION=21.1.0
FROM node:${NODE_VERSION}

RUN apt-get update \
    && apt-get install -y vim \
    && rm -rf /var/lib/apt/lists/*

ENV PORT=3001
ENV MESSAGE="Hello Docker!"

WORKDIR /app

COPY package*.json ./
RUN npm install
COPY . .

HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
    CMD [ "curl","-f","http://localhost:3001" ]

EXPOSE 3001
CMD ["node", "index.js"]

```

Este Dockerfile contém várias instruções importantes que exploraremos em detalhes a seguir.

## 3. **Instruções Detalhadas do Dockerfile**

### **FROM e ARG**

- **FROM**: Especifica a imagem base a partir da qual sua imagem será construída.
  ```
    FROM node:${NODE_VERSION}

  ```
- **ARG**: Define variáveis de build que podem ser passadas durante a construção da imagem.
  ```
    ARG NODE_VERSION=21.1.0

  ```

**Explicação:**

- Estamos usando o **ARG** `NODE_VERSION` para permitir a parametrização da versão do Node.js. Isso facilita a atualização ou alteração da versão sem modificar o Dockerfile.
- **Uso durante o build:**
  ```
    docker build --build-arg NODE_VERSION=16.13.0 -t my-node-app .

  ```

### **RUN**

- Executa comandos durante a construção da imagem.
  ```
    RUN apt-get update \
        && apt-get install -y vim \
        && rm -rf /var/lib/apt/lists/*

  ```

**Explicação:**

- **apt-get update**: Atualiza a lista de pacotes disponíveis.
- **apt-get install -y vim**: Instala o editor `vim`. Isso pode ser útil para depuração dentro do container, mas em ambientes de produção, recomenda-se minimizar a instalação de pacotes adicionais para reduzir o tamanho da imagem.
- **rm -rf /var/lib/apt/lists/**: Remove os arquivos de lista de pacotes para reduzir o tamanho da imagem.

### **ENV**

- Define variáveis de ambiente que estarão disponíveis no container em tempo de execução.
  ```
    ENV PORT=3001
    ENV MESSAGE="Hello Docker!"

  ```

**Explicação:**

- **PORT** e **MESSAGE** são usadas pela aplicação para configurar a porta de escuta e a mensagem a ser exibida.

### **WORKDIR**

- Define o diretório de trabalho dentro do container.
  ```
    WORKDIR /app

  ```

**Explicação:**

- Define `/app` como o diretório onde os comandos subsequentes serão executados, facilitando o gerenciamento dos arquivos da aplicação.

### **COPY e Reaproveitamento de Cache**

- **COPY**: Copia arquivos do sistema host para o sistema de arquivos do container.
  ```
    COPY package*.json ./
    RUN npm install
    COPY . .

  ```

**Estratégia para Reaproveitamento de Cache:**

- **Por que copiar primeiro o `package*.json` antes do restante do código?**
  - Ao copiar apenas os arquivos de dependência (`package.json` e `package-lock.json`) e executar `npm install`, o Docker pode armazenar em cache esta camada.
  - Se o código da aplicação mudar, mas as dependências permanecerem as mesmas, o Docker reutilizará o cache desta camada, acelerando o processo de build.

**Exemplo:**

- **Etapa 1:** Copia os arquivos de dependência.
  ```
    COPY package*.json ./

  ```
- **Etapa 2:** Instala as dependências.
  ```
    RUN npm install

  ```
- **Etapa 3:** Copia o restante do código.
  ```
    COPY . .

  ```

### **Uso do .dockerignore**

Crie um arquivo `.dockerignore` para excluir arquivos e diretórios desnecessários do contexto de build.

**Exemplo de .dockerignore:**

```
node_modules
npm-debug.log
Dockerfile
.dockerignore
.git

```

**Explicação:**

- **node_modules**: Evita copiar dependências já instaladas, garantindo que elas sejam instaladas dentro do container.
- **Dockerfile e .dockerignore**: Não são necessários dentro da imagem.
- **.git**: Exclui os arquivos de controle de versão.

### **CMD e ENTRYPOINT**

### **CMD**

- Define o comando padrão a ser executado quando um container é iniciado a partir da imagem.
  ```
    CMD ["node", "index.js"]

  ```

### **ENTRYPOINT**

- Define o executável padrão do container que não é facilmente sobrescrito.

**Diferença entre CMD e ENTRYPOINT:**

- **CMD** pode ser sobrescrito ao passar um comando no `docker run`.
- **ENTRYPOINT** é fixo e qualquer argumento passado será adicionado após o ENTRYPOINT.

**Exemplo na Aplicação Go:**

No Dockerfile da aplicação Go:

```
FROM scratch
USER 1001
COPY --from=builder /app/server /server
ENTRYPOINT ["./server"]

```

**Explicação:**

- **ENTRYPOINT ["./server"]**: Define o executável principal do container.
- Ao executar `docker run my-go-app`, o container executará `./server`.
- Se passarmos argumentos, por exemplo `docker run my-go-app 8080`, o container executará `./server 8080`.

### **USER e Segurança**

- Define o usuário sob o qual os processos dentro do container serão executados.
  ```
    RUN useradd -m mynode
    RUN chown -R mynode /app
    USER mynode

  ```

**Explicação:**

- **useradd**: Cria um novo usuário `mynode`.
- **chown**: Altera a propriedade dos arquivos para o usuário `mynode`.
- **USER mynode**: Define que os comandos subsequentes e o processo principal serão executados como `mynode`.
- **Nota:** Estas linhas estão comentadas no Dockerfile fornecido. Para melhorar a segurança, recomenda-se descomentá-las e usar um usuário não root.

### **HEALTHCHECK**

- Permite que o Docker verifique a saúde do container em intervalos regulares.
  ```
    HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
        CMD [ "curl","-f","http://localhost:3001" ]

  ```

**Explicação:**

- **-interval=10s**: Verifica a cada 10 segundos.
- **-timeout=5s**: Timeout de 5 segundos para cada tentativa.
- **-start-period=5s**: Aguarda 5 segundos antes de iniciar as verificações.
- **-retries=3**: Considera o container unhealthy após 3 falhas consecutivas.
- **CMD [ "curl","-f","[http://localhost:3001](http://localhost:3001/)" ]**: Executa o comando para verificar se a aplicação está respondendo.

**Correção:**

- Certifique-se de que o comando `curl` está disponível na imagem. Se estiver usando uma imagem mínima que não inclui `curl`, você pode usar o comando `wget` ou um script em `sh`.

### **EXPOSE**

- Documenta a porta em que a aplicação estará escutando.
  ```
    EXPOSE 3001

  ```

**Explicação:**

- **EXPOSE** não publica a porta, apenas documenta. Para publicar a porta, você deve usar o `p` ou `P` ao executar o container.

### **VOLUME**

- Declara um volume que deve ser montado em um diretório específico.
  ```
    VOLUME [ "/data" ]

  ```

**Explicação:**

- Esta linha está comentada. Se sua aplicação precisa persistir dados, você pode descomentá-la para criar um volume em `/data`.

### **LABEL**

- Adiciona metadados à imagem.
  ```
    LABEL maintainer="Wesley Willians"

  ```

**Explicação:**

- Ajuda na documentação e manutenção da imagem, permitindo que informações sejam recuperadas com `docker inspect`.

## 4. **Multi-stage Builds e Otimização de Imagens**

O Docker permite otimizar suas imagens utilizando multi-stage builds, o que ajuda a reduzir o tamanho da imagem final, especialmente para linguagens compiladas como Go.

**Dockerfile da Aplicação Go:**

```
FROM golang:latest AS builder

LABEL maintainer="Wesley Willians"

WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o server main.go

Final stage
FROM scratch
USER 1001
COPY --from=builder /app/server /server
ENTRYPOINT ["./server"]

```

**Explicação:**

- **Primeiro Estágio (builder):**
  - Usa a imagem `golang:latest` que contém todas as ferramentas necessárias para compilar a aplicação.
  - Compila o binário estático com otimizações (`ldflags="-s -w"` reduz o tamanho do binário).
- **Segundo Estágio (imagem final):**
  - Usa a imagem `scratch`, que é vazia, resultando em uma imagem muito pequena.
  - Copia apenas o binário compilado do estágio anterior.
  - Define o usuário e o entrypoint.

**Observação sobre Imagens Otimizadas:**

- **Imagens Alpine e Slim:**
  - Você pode usar `golang:alpine` ou `golang:slim` no primeiro estágio para reduzir ainda mais o tamanho da imagem de build.
  - Exemplo:
    ```
      FROM golang:latest-alpine AS builder

    ```

**Benefícios:**

- **Redução de Tamanho:** A imagem final contém apenas o binário necessário para executar a aplicação.
- **Segurança:** Menor superfície de ataque, pois não inclui ferramentas desnecessárias.

## 5. **ONBUILD e Imagens Base Personalizadas**

O **ONBUILD** permite que você adicione instruções ao Dockerfile que só serão executadas quando sua imagem for usada como imagem base para outra.

**Dockerfile.base:**

```
ARG NODE_VERSION=21.1.0
FROM node:${NODE_VERSION}
WORKDIR /app

ONBUILD COPY package*.json ./
ONBUILD RUN npm install
ONBUILD COPY . .

CMD ["node", "index.js"]

```

**Dockerfile.child:**

```
FROM wesleywillians/docker-node-base:latest

```

**Explicação:**

- **Dockerfile.base**:
  - Define uma imagem base personalizada com instruções **ONBUILD**.
  - Quando outra imagem usa esta imagem como base, as instruções **ONBUILD** são executadas.
- **Uso Prático:**
  - Facilita a padronização de ambientes em equipes ou projetos.

## 6. **Passando Variáveis e Argumentos no `docker run`**

Você pode sobrescrever variáveis de ambiente e argumentos definidos no Dockerfile ao executar o container.

### **Passando Variáveis de Ambiente com `e`**

```
docker run -e MESSAGE="Hello from Docker!" -e PORT=4000 -p 4000:4000 my-node-app

```

- **e MESSAGE="Hello from Docker!"**: Define a variável de ambiente `MESSAGE`.
- **e PORT=4000**: Define a variável de ambiente `PORT`.

### **Passando Argumentos para o CMD ou ENTRYPOINT**

**Aplicação Go:**

- O Dockerfile define:
  ```
    ENTRYPOINT ["./server"]

  ```
- Para passar a porta como argumento:
  ```
    docker run -p 8080:8080 my-go-app 8080

  ```
- Isso executará `./server 8080`.

### **Sobrescrevendo o ENTRYPOINT com `-entrypoint`**

```
docker run --entrypoint /bin/sh my-go-app

```

- Permite executar um shell dentro do container.

### **Especificando o Usuário com `u`**

```
docker run -u 1001 my-node-app

```

- Executa o container com o usuário de ID `1001`.

## 7. **Exemplos Práticos Passo a Passo**

### **Aplicação Node.js**

### **Estrutura de Diretórios:**

```
- app/
  - Dockerfile
  - .dockerignore
  - package.json
  - package-lock.json
  - index.js

```

### **Conteúdo do .dockerignore:**

```
node_modules
npm-debug.log
Dockerfile
.dockerignore
.git

```

### **Dockerfile Otimizado:**

```
ARG NODE_VERSION=21.1.0
FROM node:${NODE_VERSION}

ENV PORT=3001
ENV MESSAGE="Hello Docker!"

WORKDIR /app

COPY package*.json ./
RUN npm install
COPY . .

HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
    CMD ["curl", "-f", "http://localhost:${PORT}"] || exit 1

EXPOSE ${PORT}
CMD ["node", "index.js"]

```

**Explicações Adicionais:**

- **Uso de Variáveis no HEALTHCHECK e EXPOSE:**
  - Utilizamos `${PORT}` para referenciar a variável de ambiente definida anteriormente.

### **Código da Aplicação (index.js):**

```
const express = require("express");
const app = express();
const port = process.env.PORT || 3000;
const message = process.env.MESSAGE || "Hello World!";

app.get("/", (req, res) => {
  res.send(message);
});

app.get("/health", (req, res) => {
  res.sendStatus(200);
});

app.listen(port, () => {
  console.log(`Server is running on port ${port}`);
});

```

**Observação:**

- Adicionamos o endpoint `/health` para o HEALTHCHECK funcionar corretamente.

### **Comandos para Build e Run:**

- **Build da Imagem:**
  ```
    docker build -t my-node-app .

  ```
- **Executando o Container:**
  ```
    docker run -p 3001:3001 my-node-app

  ```
- **Passando Variáveis de Ambiente:**
  ```
    docker run -e MESSAGE="Hello from Docker!" -e PORT=4000 -p 4000:4000 my-node-app

  ```

### **Aplicação Go**

### **Dockerfile com Multi-stage Build:**

```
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

### **Código da Aplicação (main.go):**

```
package main

import (
  "fmt"
  "net/http"
  "os"
)

func main() {
  args := os.Args[1:]

  port := "8080"
  if len(args) > 0 {
    port = args[0]
  }

  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, Docker!")
  })

  http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
  })

  fmt.Printf("Starting server on port :%s\n", port)
  http.ListenAndServe(":"+port, nil)
}

```

**Observação:**

- Modificamos o código para aceitar argumentos de linha de comando para a porta e adicionamos o endpoint `/health`.

### **Comandos para Build e Run:**

- **Build da Imagem:**
  ```
    docker build -t my-go-app .

  ```
- **Executando o Container:**
  ```
    docker run -p 8080:8080 my-go-app

  ```
- **Passando Argumentos para Especificar a Porta:**
  ```
    docker run -p 9090:9090 my-go-app 9090

  ```

## 8. **Resumo e Melhores Práticas**

- **Reaproveitamento de Cache:**
  - Copie os arquivos de dependência antes do código-fonte para maximizar o uso do cache.
- **Uso do .dockerignore:**
  - Exclua arquivos e diretórios desnecessários para reduzir o contexto de build.
- **CMD vs ENTRYPOINT:**
  - **CMD** pode ser sobrescrito e define comandos padrão.
  - **ENTRYPOINT** define o executável principal e é menos suscetível a ser sobrescrito.
- **Passando Variáveis e Argumentos:**
  - Use `e` ou `-env` no `docker run` para passar variáveis de ambiente.
  - Passe argumentos diretamente para sobrescrever o **CMD**.
- **Multi-stage Builds:**
  - Utilize para reduzir o tamanho da imagem final.
  - Use imagens base otimizadas (e.g., `alpine`) no estágio de build quando apropriado.
- **HEALTHCHECK:**
  - Implemente um endpoint `/health` para verificar a saúde da aplicação.
  - Certifique-se de que as ferramentas usadas no HEALTHCHECK (e.g., `curl`) estão disponíveis na imagem.
- **Segurança com USER:**
  - Execute processos com usuários não root para melhorar a segurança.
- **LABEL e Metadados:**
  - Adicione labels para facilitar a manutenção e automação.


---

# Parte II — Caderno complementar do mentor

## 1. Ambiente de desenvolvimento e solução de problemas

Ambiente principal: Windows 11, VS Code, Git Bash (UCRT64) e Docker Desktop com backend Linux. PowerShell e Bash no Linux são alternativas. Git Bash não é uma distribuição Linux: pode converter automaticamente caminhos enviados a programas Windows.

No VS Code, use `Ctrl+Shift+P` → `Terminal: Select Default Profile` → Git Bash. Encerre o terminal antigo pelo ícone de lixeira e abra outro. Se necessário, configure `"terminal.integrated.defaultProfile.windows": "Git Bash"` no settings.json. A extensão Container Tools da Microsoft auxilia na edição de Dockerfiles; a extensão Go auxilia com Go, gopls e dlv.

```bash
node -v
npm -v
npx -v
git --version
docker version
docker compose version
docker info
go version
go env GOROOT
go env GOPATH
```

No Windows, se Node ou Go não estiverem instalados, use os instaladores oficiais ou PowerShell:

```powershell
winget install OpenJS.NodeJS.LTS
winget install --id GoLang.Go -e
Test-Path "C:\Program Files\nodejs\node.exe"
Test-Path "C:\Program Files\Git\bin\bash.exe"
```

Reabra o VS Code para atualizar PATH. Se necessário, temporariamente: `$env:Path += ";C:\Program Files\nodejs"`. Se npm.ps1 estiver bloqueado, consulte `Get-ExecutionPolicy -List`. Prefira `npm.cmd -v`, `npm.cmd init` ou Git Bash; se autorizado, `Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned`. Não use Bypass permanente. No Linux, instale versões suportadas pelos procedimentos oficiais de Node e Go (links ao final); os pacotes da distribuição podem estar desatualizados. A versão do host é independente da imagem Docker. No VS Code, Go: Install/Update Tools instala ferramentas como gopls e dlv.

## 2. Imagem personalizada Node.js

No diretório `01-docker-in-practice/mynode_app`, inicialize o projeto com `npm init -y` e instale Express com `npm install express`. Execute `node index.js` e teste em outro terminal com `curl http://localhost:3001` (ou porta configurada no código). No PowerShell, use `curl.exe http://localhost:3001`. O erro `curls` é um erro de digitação. Se o processo retornar ao prompt, verifique se o servidor continua ativo.

Primeiro Dockerfile didático (sem instalação de dependências):

```dockerfile
# Use the official Node.js image as the base image
FROM node:latest
# Set the working directory inside the image
WORKDIR /app
# Copy application files from the build context
COPY . .
# Define the default runtime command
CMD ["node", "index.js"]
```

O CMD em formato JSON usa vírgula, não ponto. O comando correto é `docker build`, não `docker biuld`. COPY usa o contexto de build, não necessariamente a pasta do Dockerfile. Não copie node_modules do Windows para Linux.

```bash
docker build -t dm/docker-node-exemple:latest .
docker images dm/docker-node-exemple
docker run -d --name mynode -p 3001:3001 dm/docker-node-exemple:latest
docker ps
docker logs mynode
```

A tag é uma referência mutável; reconstruir a mesma tag não altera containers existentes. Reiniciar também não troca a imagem. Reconstrua e recrie o container, preservando dados importantes em volumes.

```javascript
let image = { version: 1 };
const container = image;
image = { version: 2 };
console.log(image.version); // 2
console.log(container.version); // 1
```

```bash
docker image inspect dm/docker-node-exemple:latest --format='{{.Id}}'
docker container inspect mynode --format='{{.Image}}'
docker rm -f mynode
docker run -d --name mynode -p 3001:3001 dm/docker-node-exemple:latest
```

A remoção perde a camada gravável do container. Bind mounts podem refletir mudanças de arquivos sem rebuild, mas a aplicação pode precisar recarregar.

## 3. ARG, ENV, cache e segurança

Comandos originais solicitados para registro:

```bash
docker build --build-arg NODE_VERSION=21.0.0 -t dm/docker-node-exemple:latest .
docker run -p 3001:3001 -e MESSAGE="Hello Dayan" dm/docker-node-exemple:latest
```

ARG antes de FROM permite parametrizar a base; redeclare no estágio se precisar usar o argumento nele. ENV permanece disponível no build subsequente e no runtime. Não use ARG ou ENV para segredos de build; prefira secret mounts. O prefixo v de `node -v` não pertence necessariamente à tag: `node:v26.14.0` falhou. Consulte tags disponíveis; `docker pull node:26.14.0` testa a existência. Node 21 e 16 são exemplos históricos, não recomendações de produção. Use versão suportada e verificada.

Dockerfile complementar Node.js (pressupõe package-lock.json, Express e endpoint /health):

```dockerfile
# Build-time argument used to define the Node.js version
ARG NODE_VERSION=24
# Base image with the specified Node.js version
FROM node:${NODE_VERSION}
# Environment variables available at build time and runtime
ENV PORT=3001
ENV MESSAGE="Hello Docker!"
# Set the working directory inside the image
WORKDIR /app
# Copy dependency manifest files to leverage Docker layer caching
COPY package*.json ./
# Install dependencies using the lock file for reproducible builds
RUN npm ci
# Copy application files into the working directory
COPY . .
# Create a non-root user with a home directory
RUN useradd --create-home mynode
# Recursively change ownership of the application directory to the mynode user
RUN chown -R mynode /app
# Run subsequent instructions and the application as a non-root user
USER mynode
# Check application health using the configured runtime port
HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
    CMD node -e 'fetch("http://localhost:"+process.env.PORT+"/health").then(r=>process.exit(r.ok?0:1)).catch(()=>process.exit(1))'
# Document the default application port
EXPOSE 3001
# Default command executed when the container starts
CMD ["node", "index.js"]
```

Alternativas estudadas:

```dockerfile
# Install application dependencies
RUN npm install
# Check application health by sending an HTTP request every 10 seconds
HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
    CMD ["curl", "-f", "http://localhost:3001"]
# Declare a volume for persistent application data
VOLUME ["/data"]
```

O curl precisa existir. O start-period é uma tolerância inicial a falhas, não necessariamente um atraso antes da primeira verificação. Docker não reinicia automaticamente apenas por status unhealthy. EXPOSE documenta; -p publica explicitamente, -P publica portas expostas em portas aleatórias. ENV PORT só altera a aplicação se ela ler process.env.PORT. VOLUME cria volume anônimo se não houver montagem explícita; --rm remove volumes anônimos associados, não os nomeados. Garanta permissões de escrita em /data. `chown` (não `chow`) muda proprietário, não é sinônimo de chmod. Em Alpine, useradd pode não existir; use ferramentas adequadas à distribuição.

```bash
docker run -d --name mynode -p 3002:3002 -e PORT=3002 -e MESSAGE="Hello Full Cycle!" dm/docker-node-exemple:latest
docker exec -it mynode bash
whoami
id
docker run -d --user mynode -p 3004:3001 dm/docker-node-exemple:latest
docker volume create my_volume
docker run -d --name mynode-volume -p 3003:3001 -v my_volume:/data dm/docker-node-exemple:latest
docker volume ls
docker volume inspect my_volume
```

Use nomes e portas livres; os exemplos são alternativas, não uma sequência para executar integralmente. O usuário mynode precisa existir na imagem. No Git Bash, se caminhos absolutos internos forem convertidos indevidamente, use MSYS_NO_PATHCONV=1.

Bind mount (executar da pasta mynode_app):

```bash
# Git Bash on Windows
MSYS_NO_PATHCONV=1 docker run -d --name mynode-bind -p 3002:3001 -v "$(pwd -W):/app" dm/docker-node-exemple:latest
# Linux Bash
docker run -d --name mynode-bind -p 3002:3001 -v "$(pwd):/app" dm/docker-node-exemple:latest
```

```powershell
docker run -d --name mynode-bind -p 3002:3001 -v "${PWD}:/app" dm/docker-node-exemple:latest
```

O bind mount sobre /app oculta arquivos e dependências existentes na imagem. Para desenvolvimento, planeje um volume separado para node_modules ou monte apenas o código necessário.

## 4. Arquivos de exclusão e otimização

Exemplo .dockerignore para mynode_app:

```gitignore
# Dependencies
node_modules
# Log files
npm-debug.log*
*.log
# Version control
.git
.gitignore
# Environment variables and secrets
.env
.env.*
!.env.example
# Build artifacts
dist/
build/
coverage/
# IDE configuration
.vscode/
.idea/
# Operating system files
.DS_Store
Thumbs.db
```

Para mygo_app, acrescente main, server, *.exe e *.test ao .dockerignore se forem artefatos locais. Não exclua main.go, go.mod ou go.sum. .dockerignore limita o contexto Docker; .gitignore limita arquivos não rastreados pelo Git. Ajuste dist/build se forem necessários ao build.

.gitignore na raiz (regras amplas de bibliotecas e *.out são opcionais; mantenha arquivos necessários):

```gitignore
# Dependencies
node_modules/
# Environment variables
.env
.env.*
!.env.example
# Logs
*.log
npm-debug.log*
# Build output
dist/
build/
bin/
# Operating system files
.DS_Store
Thumbs.db
# Python
__pycache__/
.venv/
*.pyc
# Go binaries
*.exe
*.exe~
*.dll
*.so
*.dylib
# Go test binaries
*.test
# Go test coverage
*.out
coverage/
# Go workspace (if local only)
go.work
go.work.sum
# Go application binaries generated locally
/01-docker-in-practice/mygo_app/main
/01-docker-in-practice/mygo_app/server
```

Versione Dockerfile, .dockerignore, .gitignore, fontes, package.json, package-lock.json, go.mod e go.sum quando existirem. go.work pode ser versionado se compartilhado intencionalmente. Arquivos já rastreados não são removidos pelo ignore; use git rm --cached apenas nos artefatos que deseja deixar de rastrear.

```bash
git add .gitignore
git commit -m "chore: update gitignore for Go development"
git push
```

Imagens Debian padrão, slim e Alpine têm diferentes ferramentas e bibliotecas (glibc versus musl). Compare compatibilidade e tamanho; menor não significa automaticamente mais segura. Exemplos: node:24, node:24-slim, node:24-alpine. Não presumir tamanhos ou disponibilidade de tags sem verificar.

```dockerfile
# Update package lists, install Vim, and remove cached package lists to reduce image size
RUN apt-get update \
    && apt-get install -y vim \
    && rm -rf /var/lib/apt/lists/*
```

```dockerfile
# Install Vim without recommended packages and clean up package lists
RUN apt-get update \
    && apt-get install -y --no-install-recommends vim \
    && rm -rf /var/lib/apt/lists/*
```

Use lists no plural. && só prossegue se a etapa anterior tiver sucesso. Limpe no mesmo RUN para evitar guardar listas em layers anteriores. Alpine usa apk. Evite Vim em produção se desnecessário.

## 5. Go e Multistage Build

Na pasta mygo_app, `go run main.go` executa localmente. `go build -o main.exe main.go` e `./main.exe` no Git Bash ou PowerShell (`.\main.exe` também funciona no PowerShell); Linux: `go build -o main main.go` e `./main`. Teste em outro terminal com curl (curl.exe no PowerShell). Se o servidor imprime a mensagem e termina, verifique o erro de ListenAndServe; use log.Fatal para não ignorá-lo. O motivo da falha local observada não foi confirmado.

Single-stage original comentado:

```dockerfile
# Use the official Go image as the base image
FROM golang:latest
# Set the working directory inside the image
WORKDIR /app
# Copy application files into the working directory
COPY . .
# Compile the Go application with CGO disabled
RUN CGO_ENABLED=0 go build -o server main.go
# Default command executed when the container starts
CMD ["./server"]
```

Multistage desenvolvido durante as aulas, com comentários detalhados:

```dockerfile
# Stage 1: Build the Go application using the official Go image
# AS builder assigns a name to this stage so it can be referenced later
FROM golang:latest AS builder
# Create and set /app as the working directory inside the image
WORKDIR /app
# Copy all files from the build context into the working directory,
# excluding files and directories defined in .dockerignore
COPY . .
# Compile the Go application:
# CGO_ENABLED=0 disables C integration through CGO
# -ldflags passes additional flags to the Go linker
# -s omits the symbol table and debug information (implies -w)
# -w disables DWARF debug information
# -o server defines the output binary name
# main.go is the source file to compile
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o server main.go
# Stage 2: Create a minimal runtime image
# scratch is an empty base without a Linux distribution, shell or compiler
FROM scratch
# Run the application using a non-root user with UID 1001
# This reduces privileges and follows the principle of least privilege
USER 1001
# Copy only the compiled binary from the builder stage
# --from=builder references the stage named in the first FROM instruction
# /app/server is the source path in the builder stage
# /server is the destination path in the final image
COPY --from=builder /app/server /server
# Define the main executable of the container using the exec form.
# Unlike CMD, ENTRYPOINT is not replaced by arguments passed to docker run.
# Instead, those arguments are appended to the executable as parameters.
# ENTRYPOINT can be explicitly overridden using the --entrypoint flag.
ENTRYPOINT ["./server"]
```

A versão anterior usava `CMD ["./server"]`. Caminho absoluto `/server` é uma alternativa mais robusta. CGO desabilitado facilita binário autocontido, mas aplicações podem precisar de certificados CA, timezone ou outros arquivos. USER 1001:1001 explicita também o grupo. Fixe versões de base em produção. A imagem final não herda ferramentas ou labels do builder automaticamente.

```bash
docker build -t dm/docker-golang-example:latest .
docker images dm/docker-golang-example
docker run -d --name mygo -p 8080:8080 dm/docker-golang-example:latest
docker ps
docker logs mygo
curl http://localhost:8080
```

No PowerShell use curl.exe. Build confirmado pelo log; execução HTTP e comparação de tamanhos não confirmadas. docker ps lista containers em execução, docker ps -a todos os containers, docker images as imagens. Para comparar, construa a versão single-stage com outra tag e consulte docker images; não invente tamanhos.

## 6. ENTRYPOINT, CMD e o erro observado

```bash
docker run --rm dm/docker-golang-example ls -la
```

Erro observado com CMD: `exec: "ls": executable file not found in $PATH`. Os argumentos substituem CMD, mas scratch não contém ls, bash, sh, curl ou Go. Com ENTRYPOINT em forma exec, o comando resultante é `./server ls -la`; isso não executa ls. No código Go do resumo oficial, o primeiro argumento é tratado como porta, portanto ls não é uma porta válida. Para testar ls use `docker run --rm busybox ls -la`.

CMD fornece comando padrão ou argumentos padrão para ENTRYPOINT. ENTRYPOINT em forma exec define o executável e recebe os argumentos do docker run no lugar do CMD. `--entrypoint` permite substituí-lo explicitamente, desde que o executável exista. Forma shell usa um shell e tem comportamento diferente quanto a argumentos e sinais. Prefira exec para o processo principal receber sinais diretamente. Exemplo: ENTRYPOINT ["echo"] e CMD ["Hello Docker!"] resultam em echo Hello Docker!; argumentos no run substituem Hello Docker!.

## 7. LABEL e ONBUILD

```dockerfile
# Define the maintainer responsible for maintaining the Docker image
LABEL maintainer="Dayan"
# Identify the intended deployment environment for this image.
# This is metadata only and does not configure environment variables.
LABEL env="production"
# Enable Traefik discovery through its configured Docker provider
LABEL traefik.enable="true"
```

Corrigimos traefix.enable para traefik.enable. A label não instala Traefik nem configura sozinha todas as rotas. LABEL é metadado; ENV é variável de ambiente. Coloque labels no estágio final se devem aparecer na imagem final. Prefira chaves OCI como org.opencontainers.image.authors, .title, .description, .version e .revision (com prefixo completo).

```bash
docker image inspect --format='{{json .Config.Labels}}' dm/docker-golang-example:latest
docker images --filter "label=env=production"
```

ONBUILD registra gatilhos executados logo após FROM no build da imagem filha, usando o contexto da filha. Não executa no build da base nem no runtime. Exemplo complementar (não código confirmado da aula):

```dockerfile
# Dockerfile.base
FROM node:24
WORKDIR /app
# Copy dependency manifests during the child image build
ONBUILD COPY package*.json ./
# Install dependencies during the child image build
ONBUILD RUN npm ci
# Copy source files from the child build context
ONBUILD COPY . .
CMD ["node", "index.js"]
```

```dockerfile
# Dockerfile.child
FROM mynode-base:latest
```

```bash
docker build -f Dockerfile.base -t mynode-base:latest .
docker build -f Dockerfile.child -t mynode-app:latest .
```

A filha precisa dos manifests e lockfile no contexto. Gatilhos são consumidos na filha e não propagados automaticamente aos descendentes. Padroniza builds, mas oculta etapas e pode dificultar manutenção.

## 8. Erratas e ressalvas do resumo oficial

O texto da Parte I foi preservado, inclusive exemplos históricos e inconsistências. Para executar os exemplos, considere:

- No primeiro Dockerfile Go da seção 4, `Final stage` precisa ser comentário: `# Final stage`.
- O HEALTHCHECK otimizado da seção 7 mistura JSON com `|| exit 1` e espera expansão de variável em forma exec. Use forma shell: `HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 CMD curl -f "http://localhost:${PORT}/health" || exit 1` (curl instalado), ou a alternativa Node acima. O endpoint /health precisa ser efetivamente consultado.
- A opção --start-period é tolerância inicial a falhas. As opções CLI corretas são -p, -P, -e/--env, -u/--user e --entrypoint.
- `docker run --entrypoint /bin/sh my-go-app` não funciona na imagem scratch apresentada: não existe shell. Em Git Bash, caminhos internos podem exigir MSYS_NO_PATHCONV=1.
- ENTRYPOINT não é imutável: --entrypoint o substitui. Argumentos adicionais em forma exec substituem CMD, quando presente.
- A label no builder não passa automaticamente ao estágio scratch. Verifique tags como golang:slim ou golang:latest-alpine antes de usar; não presumir disponibilidade.
- COPY lê o contexto de build, não qualquer arquivo do host. ENV também vale para instruções de build subsequentes. EXPOSE não publica portas. VOLUME não garante permissões ou backup.
- O exemplo Go ignora o erro de ListenAndServe. Acrescente import "log" e use `log.Fatal(http.ListenAndServe(":"+port, nil))` para evidenciar falhas.
- Node 16 e 21 são versões históricas sem suporte. latest é tag mutável, não garantia de versão mais recente ou segura.

## 9. Revisão e acompanhamento

Módulo concluído em 10/12/2026: 12 videoaulas e resumo, 2h15min17s. Objetivos individuais não confirmados. Build Go multistage evidenciado; execução HTTP, comparação de tamanhos e domínio prático pendentes. Avaliação final ainda não realizada.

Exercícios propostos: reconstruir imagem mantendo a tag e comparar IDs de containers antigos e novos; alterar ENV em runtime; verificar usuário e healthcheck; comparar single-stage e multistage; demonstrar CMD versus ENTRYPOINT; inspecionar labels; construir base ONBUILD e filha. Registre resultados antes de classificar conhecimento como consolidado.

## Referências complementares

- Dockerfile reference: https://docs.docker.com/reference/dockerfile/
- Docker build best practices: https://docs.docker.com/build/building/best-practices/
- Multi-stage builds: https://docs.docker.com/build/building/multi-stage/
- Build context: https://docs.docker.com/build/concepts/context/
- Node.js downloads: https://nodejs.org/en/download
- Go installation: https://go.dev/doc/install
- Go linker: https://pkg.go.dev/cmd/link
- Traefik Docker provider: https://doc.traefik.io/traefik/providers/docker/
- OCI annotations: https://github.com/opencontainers/image-spec/blob/main/annotations.md

Referências indicadas para consulta; não foram verificadas online nesta geração.
