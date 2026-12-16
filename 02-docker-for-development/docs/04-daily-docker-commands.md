# Daily Docker Commands

Guia de consulta rápida para desenvolvimento com Docker e Docker Compose. Baseado nas anotações das aulas, com correções de sintaxe e complementos técnicos.

> Os exemplos utilizam `compose.dev.yaml`, o serviço `web` e o perfil `debug`. Substitua-os pelos nomes do seu projeto. Quando `COMPOSE_FILE` estiver configurado, o parâmetro `-f` pode ser omitido.

## 01. Diagnóstico e resolução de problemas

```bash
# Check Docker client and server connectivity
docker version
docker info

# Inspect containers, projects and resource usage
docker ps -a
docker compose ls
docker compose -f compose.dev.yaml ps -a
docker compose -f compose.dev.yaml logs --tail 100 web
docker compose -f compose.dev.yaml logs -f web
docker system df
```

| Sintoma | Verificação |
|---|---|
| Daemon indisponível | `docker version` e estado do Docker Engine ou Desktop |
| Container encerrado | `docker compose ps -a` e `docker compose logs web` |
| Porta ocupada | `docker ps` e processos do host |
| YAML inválido | `docker compose config -q` |
| Permissão negada | `id`, `ls -ln` e configuração de volumes |

Em Linux com Docker Engine instalado como serviço:

```bash
# Restart Docker Engine (may interrupt running workloads)
sudo systemctl restart docker
# Alternative on systems supporting the service command
sudo service docker restart
```

No Windows, em PowerShell, quando for necessário reiniciar o ambiente WSL:

```powershell
wsl --shutdown
```

Isso encerra todas as distribuições WSL em execução. Reinicie o Docker Desktop se necessário. Não é um comando para executar dentro de um container nem uma solução universal para falhas do Docker.

## 02. Docker Compose com e sem `-d`

```bash
# Start services and attach to their output
docker compose -f compose.dev.yaml up
# Start services in the background
docker compose -f compose.dev.yaml up -d
# Build images before starting services
docker compose -f compose.dev.yaml up --build -d
# Follow logs without attaching to the service lifecycle
docker compose -f compose.dev.yaml logs -f web
# Stop and remove project containers and managed networks
docker compose -f compose.dev.yaml down
```

`Ctrl+C` no `up` em primeiro plano interrompe os serviços; no `logs -f`, interrompe apenas o acompanhamento dos logs. `down` não remove volumes nomeados por padrão. Evite `down -v` sem verificar quais dados serão removidos.

## 03. Docker Compose run

```mermaid
flowchart TD
    A[Compose service definition] --> B[up]
    A --> C[run]
    B --> D[Running service container]
    C --> E[New one-off container]
    D --> F[exec: command in existing container]
```

```bash
# Create a one-off container using the service configuration
docker compose -f compose.dev.yaml run web
# Start a shell in a new container and remove it on exit
docker compose -f compose.dev.yaml run --rm web bash
# Run tests without starting service dependencies
docker compose -f compose.dev.yaml run --rm --no-deps web npm test
# Execute a command in an already running service
docker compose -f compose.dev.yaml exec web bash
```

| Comando | Finalidade |
|---|---|
| `up` | Criar e iniciar serviços |
| `run` | Criar container para tarefa pontual |
| `exec` | Executar comando em container em execução |

`run` não publica as portas do serviço por padrão; use `--service-ports` quando necessário. O comando fornecido substitui o CMD do serviço, mas não necessariamente seu ENTRYPOINT. Use `sh` se a imagem não tiver Bash.

## 04. Docker Compose build

```bash
# Build an image from the current directory
docker build -t myapp:dev .
# Build using a custom Dockerfile
docker build -f Dockerfile.dev -t myapp:dev .
# Build all services with a build definition
docker compose -f compose.dev.yaml build
# Build a single service
docker compose -f compose.dev.yaml build web
# Bypass build cache
docker compose -f compose.dev.yaml build --no-cache web
# Check for updated base images
docker compose -f compose.dev.yaml build --pull web
# Rebuild and start services
docker compose -f compose.dev.yaml up --build -d
```

Construir uma imagem não substitui automaticamente containers existentes. `--no-cache` não limpa o cache armazenado nem garante atualização da imagem base.

## 05. Acesso ao container como root

```bash
# Use the configured default user
docker compose -f compose.dev.yaml exec web bash
# Override the user for this command only
docker compose -f compose.dev.yaml exec -u root web bash
# Equivalent numeric UID
docker compose -f compose.dev.yaml exec -u 0 web bash
# Inspect the current identity inside the container
whoami
id
```

Use root somente para tarefas administrativas necessárias. A opção `-u` pertence ao subcomando `exec` (ou `run`), não ao comando global `docker compose`. Alterações na camada gravável não são incorporadas à imagem; alterações em volumes e bind mounts podem persistir.

## 06. Docker Compose config

```bash
# Resolve and display the Compose model
docker compose -f compose.dev.yaml config
# Validate without printing the model
docker compose -f compose.dev.yaml config -q
# Inspect configuration with an enabled profile
docker compose -f compose.dev.yaml --profile debug config
# Merge configuration files in order
docker compose -f compose.yaml -f compose.override.yaml config
# Inspect individual aspects of the model
docker compose config --services
docker compose config --profiles
docker compose config --images
docker compose config --volumes
docker compose config --environment
```

`config` resolve interpolação e combinação de arquivos sem iniciar containers. Não comprova disponibilidade de portas, conectividade ou saúde dos serviços. A saída pode conter credenciais; não publique em logs públicos.

## 07. Variáveis predefinidas do Docker Compose

```bash
# Set the Compose file for one command (Bash)
COMPOSE_FILE=compose.dev.yaml docker compose config
# Set the variable for the current shell session
export COMPOSE_FILE=compose.dev.yaml
docker compose config
# Remove the shell override
unset COMPOSE_FILE
# Enable a profile explicitly
docker compose --profile debug up -d
docker compose --profile debug down
```

PowerShell:

```powershell
$env:COMPOSE_FILE = 'compose.dev.yaml'
docker compose config
Remove-Item Env:COMPOSE_FILE
```

Exemplo de `.env`:

```dotenv
# Compose CLI configuration
COMPOSE_FILE=compose.dev.yaml
COMPOSE_PROJECT_NAME=myapp-dev
COMPOSE_PROFILES=debug
```

| Variável | Finalidade |
|---|---|
| `COMPOSE_PROJECT_NAME` | Define o nome do projeto |
| `COMPOSE_FILE` | Seleciona arquivos Compose |
| `COMPOSE_PROFILES` | Ativa perfis |
| `COMPOSE_CONVERT_WINDOWS_PATHS` | Controla conversão de caminhos Windows em definições de volumes |
| `COMPOSE_PATH_SEPARATOR` | Define separador da lista de arquivos em `COMPOSE_FILE` |
| `COMPOSE_IGNORE_ORPHANS` | Desativa a detecção de containers órfãos |
| `COMPOSE_REMOVE_ORPHANS` | Habilita remoção automática de órfãos |
| `COMPOSE_PARALLEL_LIMIT` | Limita operações paralelas |
| `COMPOSE_ANSI` | Controla saída ANSI |
| `COMPOSE_STATUS_STDOUT` | Direciona mensagens de status do Compose para stdout |
| `COMPOSE_ENV_FILES` | Define arquivos de ambiente quando `--env-file` não é informado |
| `COMPOSE_DISABLE_ENV_FILE` | Desabilita carregamento automático do `.env` padrão |
| `COMPOSE_MENU` | Controla o menu interativo do Compose |
| `COMPOSE_EXPERIMENTAL` | Controla funcionalidades experimentais |
| `COMPOSE_PROGRESS` | Define formato de saída do progresso |

A disponibilidade de algumas opções depende da versão do Compose. Variáveis do shell têm precedência sobre valores do `.env` para interpolação. Flags explícitas como `-f` e `-p` prevalecem sobre as respectivas variáveis. Alterar o nome do projeto pode criar recursos distintos e causar conflitos de portas. Não habilite remoção automática de órfãos sem avaliar o impacto.

Variáveis usadas pelo Compose não são automaticamente injetadas na aplicação; use `environment` ou `env_file` para configurar o ambiente do container.

## 08. Copiando arquivos de e para containers

```mermaid
flowchart LR
    H[Host] -->|cp: upload| C[Container]
    C -->|cp: download| H
```

```bash
# Copy a directory from a container to the host
docker cp container-name:/app/reports ./reports
# Copy a file from the host to a container
docker cp ./config.json container-name:/tmp/config.json
# Equivalent explicit container subcommand
docker container cp container-name:/tmp/report.log ./report.log
# Copy using a Compose service name
docker compose -f compose.dev.yaml cp web:/tmp/report.log ./report.log
docker compose -f compose.dev.yaml cp ./config.json web:/tmp/config.json
# Select a replica when a service has multiple containers
docker compose cp --index 2 web:/tmp/report.log ./report-2.log
```

Sintaxe geral:

```text
docker cp [OPTIONS] CONTAINER:SRC_PATH DEST_PATH|-
docker cp [OPTIONS] SRC_PATH|- CONTAINER:DEST_PATH
```

O comando exige origem e destino. O `-` representa um fluxo tar via stdin ou stdout. O diretório pai do destino deve existir. `docker cp` aceita nome ou ID do container; `docker compose cp` utiliza o serviço. A cópia é pontual, não sincroniza arquivos e não modifica a imagem. Em Git Bash no Windows, se houver conversão indevida de caminhos de container, use `MSYS_NO_PATHCONV=1` e caminhos locais adequados.

## Referências oficiais

- [Docker CLI](https://docs.docker.com/reference/cli/docker/)
- [Docker Compose CLI](https://docs.docker.com/reference/cli/docker/compose/)
- [Pre-defined environment variables](https://docs.docker.com/compose/how-tos/environment-variables/envvars/)
- [Docker container cp](https://docs.docker.com/reference/cli/docker/container/cp/)
- [Docker Compose cp](https://docs.docker.com/reference/cli/docker/compose/cp/)

Os exemplos e diagramas são complementos técnicos de consulta, não uma transcrição das aulas.
