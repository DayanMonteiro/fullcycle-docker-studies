# 02 --- Dockerfile for Development

> Full Cycle 4.0 · Docker e Containers · 02.02.03 --- Dockerfile para desenvolvimento

Anotações autorais organizadas segundo a grade curricular, com exemplos práticos e complementos técnicos. O objetivo é construir ambientes de desenvolvimento reproduzíveis, seguros e eficientes, sem confundir necessidades de desenvolvimento com requisitos de produção.

## 1. Escolha do nome de arquivo Dockerfile

`Dockerfile` é o nome padrão. Arquivos específicos permitem separar ferramentas de desenvolvimento das imagens de produção.

``` text
project/
├── Dockerfile.dev
├── Dockerfile.prod
├── .dockerignore
├── .gitattributes
├── package.json
├── package-lock.json
├── start.sh
└── src/
    └── index.js
```

``` bash
docker build -f Dockerfile.dev -t my-image-node .
docker build -f Dockerfile.prod -t my-app:prod .
```

`-f` seleciona o Dockerfile; o ponto final define o contexto de build. `COPY` acessa arquivos do contexto, não necessariamente da pasta do Dockerfile. Uma alternativa é usar estágios nomeados e `--target` em um único Dockerfile.

## 2. Escolha da imagem FROM

A imagem base determina o ambiente de execução, bibliotecas e ferramentas disponíveis. Priorize compatibilidade com produção, manutenção, procedência e tamanho adequado.

``` dockerfile
# Example version used in the laboratory, not a current version recommendation
FROM node:22.8.0-slim
```

  -----------------------------------------------------------------------------------------------------------
  Base                    Característica                   Aplicação típica
  ----------------------- -------------------------------- --------------------------------------------------
  Debian slim             glibc, apt, ambiente reduzido    Desenvolvimento Node.js com dependências nativas

  Alpine                  musl, apk, imagem compacta       Aplicações compatíveis com musl

  BusyBox                 Utilitários mínimos              Tarefas auxiliares

  Distroless              Runtime com poucas ferramentas   Produção, quando compatível

  scratch                 Base vazia especial              Binários autossuficientes
  -----------------------------------------------------------------------------------------------------------

Alpine não é automaticamente melhor: bibliotecas nativas podem exigir adaptações. Imagens oficiais e pequenas também podem conter vulnerabilidades. Tags podem mudar; digests permitem fixar o conteúdo exato. Atualize versões e avalie vulnerabilidades regularmente.

``` bash
docker pull node:22.8.0-slim
docker image inspect node:22.8.0-slim
docker run --rm node:22.8.0-slim node --version
docker run --rm node:22.8.0-slim sh -c 'cat /etc/os-release'
```

## 3. Pré-ferramentas da imagem

Instale ferramentas necessárias ao desenvolvimento durante o build, como curl e Nodemon. Evite instalar ferramentas sem finalidade definida.

``` dockerfile
FROM node:22.8.0-slim

# Allow the development tool version to be overridden at build time
ARG NODEMON_VERSION=3.1.7

# Install development tools and remove package manager metadata
RUN apt-get update && \
    apt-get install -y --no-install-recommends curl && \
    rm -rf /var/lib/apt/lists/* && \
    npm install -g nodemon@${NODEMON_VERSION}
```

``` bash
docker build -f Dockerfile.dev -t my-image-node .
docker build -f Dockerfile.dev --build-arg NODEMON_VERSION=3.1.7 -t my-image-node .
docker build -f Dockerfile.dev --no-cache -t my-image-node .
docker build -f Dockerfile.dev --pull --no-cache -t my-image-node .
```

`ARG` parametriza o build; `ENV` configura variáveis disponíveis na imagem e no runtime. Nenhum dos dois deve ser usado para transportar segredos de build. `--no-cache` ignora o cache na construção, mas não o apaga nem força atualização da imagem base; `--pull` solicita essa atualização.

## 4. Determinando um usuário padrão

Execute a aplicação com privilégios mínimos. A imagem oficial Node.js utilizada no laboratório já oferece o usuário `node`. Instalações de pacotes do sistema devem ocorrer antes de `USER node`.

``` dockerfile
# Prepare writable application directories as root
RUN mkdir -p /home/node/app/node_modules && \
    chown -R node:node /home/node/app

# Run subsequent instructions and the application as an unprivileged user
USER node
```

No Linux, permissões são avaliadas por identificadores numéricos (UID/GID), não apenas por nomes. Um usuário do host e outro do container podem ter nomes diferentes e o mesmo UID. UID 1000 é uma convenção frequente, não uma garantia. Bind mounts preservam as permissões efetivas da origem conforme o ambiente; Docker Desktop pode apresentar diferenças de mapeamento.

``` bash
id
id -u
id -g
ls -ln
docker run --rm my-image-node id
```

Para corrigir um arquivo de laboratório indevidamente pertencente ao root, em Linux/WSL:

``` bash
sudo chown "$(id -u):$(id -g)" test.txt
```

Evite `chmod 777`, alterações indiscriminadas de propriedade e execução permanente como root. Quando necessário, ajuste UID/GID no build com `usermod` e `groupmod`, verificando colisões e permissões existentes. Não edite `/etc/passwd` manualmente. Usuário não root reduz riscos, mas não substitui isolamento e outras medidas de segurança.

## 5. Diretório de trabalho

``` dockerfile
USER node
WORKDIR /home/node/app
```

`WORKDIR` define o diretório para instruções subsequentes como `RUN`, `COPY`, `CMD` e `ENTRYPOINT`. Pode criar um diretório inexistente, mas não garante que ele seja gravável pelo usuário da aplicação. Prepare permissões explicitamente antes de trocar de usuário. Um bind mount pode ocultar o conteúdo e as permissões do diretório original da imagem.

## 6. Dupla COPY e RUN

Copie primeiro os manifestos de dependências, instale os pacotes e só depois copie o código. Assim, alterações no código não invalidam desnecessariamente a camada de instalação.

``` dockerfile
# Assumes a writable WORKDIR and an existing package-lock.json
COPY --chown=node:node package*.json ./
RUN npm ci
COPY --chown=node:node . .
```

`npm ci` exige um lockfile consistente e instala as versões nele registradas. `npm install` é apropriado quando se pretende criar ou atualizar o lockfile. `USER node` não altera automaticamente a propriedade dos arquivos copiados: use `COPY --chown` quando necessário.

``` mermaid
flowchart TD
    A[Base image] --> B[Install system tools]
    B --> C[Copy dependency manifests]
    C --> D[Install dependencies]
    D --> E[Copy source code]
    F[Source code changes] --> E
    G[Lockfile changes] --> C
```

Exemplo de `.dockerignore`:

``` gitignore
node_modules
.git
.env
.env.*
!.env.example
dist
coverage
npm-debug.log*
```

`.dockerignore` reduz o contexto enviado ao builder; `.gitignore` controla arquivos não rastreados pelo Git. São mecanismos distintos.

## 7. Estratégias para melhorar performance em sincronização de arquivos

Bind mounts compartilham o código do host com o container. Montar todo o projeto pode ocultar o `node_modules` previamente instalado na imagem. Use uma montagem separada para as dependências Linux do container.

``` mermaid
flowchart LR
    A[Host source code] -->|Bind mount| B[/home/node/app]
    C[Docker volume] -->|Nested mount| D[/home/node/app/node_modules]
    B --> D
```

Linux/WSL Bash:

``` bash
docker run --rm -it \
  -v "$(pwd):/home/node/app" \
  -v /home/node/app/node_modules \
  my-image-node bash
```

Git Bash no Windows (evita conversão automática de caminhos pelo MSYS):

``` bash
MSYS_NO_PATHCONV=1 docker run --rm -it \
  -v "$(pwd -W):/home/node/app" \
  -v /home/node/app/node_modules \
  my-image-node bash
```

PowerShell:

``` powershell
docker run --rm -it -v "${PWD}:/home/node/app" -v /home/node/app/node_modules my-image-node bash
```

Um volume vazio pode receber os arquivos existentes no destino da imagem (copy-up). Se o volume já contém dados, não há atualização automática das dependências após rebuild. Se a imagem não contém dependências, o script de inicialização deve instalá-las em um diretório gravável. `--rm` remove volumes anônimos associados quando o container termina; volumes nomeados não são removidos dessa forma.

Complemento técnico: em WSL, manter projetos no filesystem Linux pode reduzir custos de acesso a arquivos em workloads intensivos. Compose Watch é uma alternativa à montagem integral, abordada no módulo de Compose. Evite sincronizar `node_modules` entre sistemas operacionais.

## 8. EXPOSE

``` dockerfile
# Document the application listening port
EXPOSE 3000
```

`EXPOSE` documenta a porta pretendida; não publica portas no host nem inicia um servidor. `-p 3000:3000` publica explicitamente a porta; `-P` publica portas expostas em portas escolhidas pelo Docker. A aplicação precisa escutar em uma interface acessível, normalmente `0.0.0.0`.

## 9. CMD vs ENTRYPOINT

  -----------------------------------------------------------------------------------------------------------------------
  Instrução                           Responsabilidade
  ----------------------------------- -----------------------------------------------------------------------------------
  CMD                                 Comando padrão ou argumentos padrão do entrypoint

  ENTRYPOINT                          Executável principal, normalmente preservado ao fornecer argumentos ao docker run
  -----------------------------------------------------------------------------------------------------------------------

``` dockerfile
CMD ["/start.sh"]
```

``` bash
docker run --rm -it my-image-node bash
```

O argumento `bash` substitui o CMD, mas não necessariamente o ENTRYPOINT herdado da imagem base. Para substituí-lo explicitamente, use `--entrypoint`. Prefira a forma exec (array JSON) para evitar uma camada de shell desnecessária. Scripts que iniciam o processo principal devem usar `exec` quando adequado, permitindo que ele receba sinais diretamente quando for PID 1.

## 10. Script de inicialização

O laboratório utilizou um script que instala dependências no runtime e mantém o container disponível para execução manual de comandos. A versão abaixo incorpora melhorias de robustez.

### Dockerfile.dev

``` dockerfile
FROM node:22.8.0-slim
ARG NODEMON_VERSION=3.1.7

# Install development tools
RUN apt-get update && \
    apt-get install -y --no-install-recommends curl && \
    rm -rf /var/lib/apt/lists/* && \
    npm install -g nodemon@${NODEMON_VERSION}

# Copy the startup script with executable permissions
COPY --chmod=755 start.sh /start.sh

# Prepare directories before dropping root privileges
RUN mkdir -p /home/node/app/node_modules && \
    chown -R node:node /home/node/app

USER node
WORKDIR /home/node/app
EXPOSE 3000
CMD ["/start.sh"]
```

### start.sh

``` bash
#!/bin/bash
set -e

# Install dependencies from the mounted project
npm install

# Keep the development container available for manual commands
exec tail -f /dev/null
```

Salve o script com LF e newline final. O projeto deve possuir `package.json` no diretório montado. A instalação em runtime é conveniente para este laboratório, mas adiciona tempo de inicialização e dependência de rede. Para execução reproduzível, considere `npm ci` com lockfile e instalação durante o build. Para iniciar automaticamente a aplicação, substitua o `tail` por um comando adequado, como `exec node src/index.js` ou `exec nodemon src/index.js` em desenvolvimento. Em produção, não use `tail` para mascarar a ausência do processo principal.

### .gitattributes

``` gitattributes
*.sh text eol=lf
```

### Execução do laboratório (Linux/WSL)

``` bash
docker build -f Dockerfile.dev -t my-image-node .
docker run -d --name node-dev \
  -v "$(pwd):/home/node/app" \
  -v /home/node/app/node_modules \
  -p 127.0.0.1:3000:3000 my-image-node
docker logs node-dev
docker exec node-dev whoami
docker exec node-dev npm list --depth=0
```

No Git Bash, aplique `MSYS_NO_PATHCONV=1` e `$(pwd -W)` conforme a seção 7. Se houver um script `start` no package.json, execute `docker exec -it node-dev npm start`. A porta só responderá quando o servidor estiver em execução.

## 11. Troubleshooting

  ---------------------------------------------------------------------------------------------------------------------------------------------
  Sintoma                                           Diagnóstico e solução
  ------------------------------------------------- -------------------------------------------------------------------------------------------
  `invalid reference format`                        Colocar o caminho do bind mount entre aspas; verificar destino absoluto e conversão MSYS.

  Arquivo criado no container não aparece no host   Inspecionar `docker inspect` e a seção Mounts; confirmar origem e destino reais.

  `node_modules` vazio                              Verificar imagem sem mounts, volume existente, instalação e permissões.

  `exec: /start.sh: not found`                      Se o arquivo existe e é executável, verificar shebang, interpretador e CRLF.

  `npm EACCES`                                      Inspecionar UID/GID e propriedade do diretório montado; preparar diretório gravável.

  Container Up apesar de erro npm                   Script continuou até `tail`; usar `set -e` e verificar logs.

  `No such container` após falha                    `--rm` pode ter removido o container; reproduzir sem essa opção para investigar.
  ---------------------------------------------------------------------------------------------------------------------------------------------

### Diagnóstico de CRLF

``` bash
docker run --rm -it my-image-node bash
# Inside the container
ls -l /start.sh
cat -A /start.sh
```

`#!/bin/bash^M$` indica CRLF. O Linux pode tentar executar `/bin/bash\r`, que não existe. Converta para LF no editor ou, em Bash, use `sed -i 's/\r$//' start.sh`. Reconstrua a imagem.

### Diagnóstico de permissões e volumes

``` bash
docker inspect node-dev --format '{{json .Mounts}}'
docker exec node-dev sh -c 'id; ls -ldn /home/node/app /home/node/app/node_modules'
```

Após corrigir permissões no Dockerfile, pode ser necessário recriar o volume anônimo de dependências. Os comandos abaixo removem o container e seus volumes anônimos: confirme que não há dados importantes antes de executá-los.

``` bash
docker stop node-dev
docker rm -v node-dev
docker build -f Dockerfile.dev -t my-image-node .
```

Reexecute o comando de criação da seção 10. Não utilize limpeza global de volumes para resolver um problema localizado. Para inspecionar consumo de armazenamento, use `docker system df`; `docker builder prune` remove cache de build não utilizado, podendo tornar builds futuros mais lentos.

## 12. Exercício complementar

Construa uma imagem de desenvolvimento Node.js que execute como usuário não root, instale dependências em um volume separado e permita editar código no host. Verifique `whoami`, `npm list --depth=0`, os mounts e os logs. Altere o código e confirme a sincronização. Explique por que uma alteração no lockfile pode exigir atualização das dependências. Por fim, diferencie um container em execução de uma aplicação pronta para receber requisições.

## 13. Referências técnicas

-   [Dockerfile reference](https://docs.docker.com/reference/dockerfile/)
-   [Build cache optimization](https://docs.docker.com/build/cache/optimize/)
-   [Bind mounts](https://docs.docker.com/engine/storage/bind-mounts/)
-   [Volumes](https://docs.docker.com/engine/storage/volumes/)
-   [Docker build CLI](https://docs.docker.com/reference/cli/docker/buildx/build/)
-   [Official Node.js Docker image](https://github.com/nodejs/docker-node)
-   [npm ci](https://docs.npmjs.com/cli/commands/npm-ci)
-   [Git attributes](https://git-scm.com/docs/gitattributes)

A grade Full Cycle 4.0 (02.02.03) orienta a sequência das seções 1--10. Os exemplos, recomendações, diagnósticos e exercícios são anotações autorais e complementos técnicos, não uma transcrição das aulas.
