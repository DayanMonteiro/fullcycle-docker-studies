# Manipulando containers

**Full Cycle 4.0 · Docker e Containers · Docker na prática · Módulo 02**

Material de estudo baseado no resumo oficial do capítulo fornecido durante as aulas. Os complementos da mentoria estão identificados separadamente. Ambiente dos exemplos: Windows 11, PowerShell e Docker Desktop. Os exemplos são independentes; nomes e portas devem estar disponíveis antes de criar novos containers.

## Parte I — Resumo do capítulo

### 1. Executando o primeiro container

```powershell
docker run hello-world
```

Se a imagem não estiver disponível localmente, o Docker a baixa e cria um container que exibe uma mensagem de confirmação. O processo termina após imprimir a mensagem.

### 2. Nomeando containers e diferentes execuções

O Docker atribui nomes automaticamente quando não se informa `--name`. Para definir um nome, executar em segundo plano ou publicar portas:

```powershell
docker run --name mynginx nginx
docker run -d --name mynginx nginx
docker run -d -p 8080:80 nginx
```

A opção `-d` executa em modo detached. A opção `-p` mapeia a porta 8080 do host para a porta 80 do container. Os dois primeiros exemplos são alternativas, pois não podem existir dois containers com o mesmo nome.

### 3. Parando, iniciando e removendo containers

```powershell
docker ps
docker ps -a
docker stop mynginx
docker start mynginx
docker rm mynginx
docker rm -f mynginx
```

`docker ps` lista containers em execução; `docker ps -a` inclui os parados. `stop` interrompe a execução, `start` inicia um container existente e `rm` remove um container parado. A opção `-f` permite remover um container em execução. A remoção normal e a forçada são alternativas, não passos consecutivos.

### 4. Attach e detach

```powershell
docker attach mynginx
```

O terminal é conectado aos fluxos do processo principal do container. A sequência Ctrl+P seguida de Ctrl+Q permite desconectar sem interromper o processo em sessões compatíveis.

**Nota técnica da mentoria:** a sequência de detach padrão é aplicável a containers iniciados com terminal interativo (`-it`). Não presuma que funcionará em qualquer sessão de attach. Ctrl+C pode enviar um sinal ao processo principal.

### 5. Executando comandos e removendo containers automaticamente

```powershell
docker run nginx ls -la
docker run -it nginx bash
docker exec -it mynginx bash
docker run --rm nginx ls -la
```

O primeiro exemplo cria um container para executar `ls -la`. O segundo cria um container com uma sessão interativa Bash. `docker run` cria e inicia um novo container; `docker exec` executa um processo adicional em um container em execução. A opção `--rm` remove automaticamente o container quando ele termina.

### 6. Removendo containers com subcomandos

```powershell
docker rm $(docker ps -a -q)
docker rm -f $(docker ps -a -q)
```

`docker ps -a -q` retorna os IDs de todos os containers. A expressão `$()` insere o resultado no comando externo. Sem `-f`, a remoção falha para containers em execução; com `-f`, inclui também os ativos.

**Nota técnica da mentoria:** os comandos acima são destrutivos e podem falhar se a lista estiver vazia. Para remover somente os containers parados, `docker container prune` é uma alternativa com confirmação. Verifique os recursos antes de remover.

### 7. Publicação de portas

```powershell
docker run -d -p 8080:80 nginx
```

Com a porta disponível e o servidor funcionando, o Nginx pode ser acessado em `http://localhost:8080`.

### 8. Execução interativa e acesso ao shell

```powershell
docker exec -it mynginx bash
```

`exec` cria um novo processo no container existente; `attach` conecta o terminal aos fluxos do processo principal. Para apenas acompanhar logs, prefira `docker logs -f mynginx`.

### Resumo da sintaxe

```text
docker run [opções] imagem [comando]
docker ps
docker ps -a
docker stop <nome|id>
docker start <nome|id>
docker rm <nome|id>
docker rm -f <nome|id>
docker exec -it <nome|id> <comando>
docker exec -it <nome|id> bash
docker rm $(docker ps -a -q)
docker rm -f $(docker ps -a -q)
```

Os marcadores entre sinais de menor e maior representam argumentos a substituir, não texto literal para executar.

## Parte II — Complementos da mentoria

### 9. Ciclo de vida e identidade

```text
Imagem -- docker create --> Created
Created -- docker start --> Running
Running -- docker stop  --> Exited
Exited  -- docker start --> Running
Exited  -- docker rm    --> Removed
Running -- docker rm -f --> Removed
```

`docker run` combina criação e inicialização. O container tem ID, nome e camada gravável próprios. Vários containers podem usar a mesma imagem. Parar não equivale a remover. Remover elimina a camada gravável; volumes nomeados e bind mounts têm ciclo de vida separado.

```powershell
docker images
docker pull hello-world
docker run --rm hello-world
docker rename old-name new-name
docker restart mynginx
docker kill mynginx
docker inspect mynginx
```

`run`, `pull` e `rmi` recebem referências de imagens; `exec`, `start`, `stop`, `rm`, `attach` e `logs` recebem referências de containers. `kill` envia SIGKILL por padrão; `stop` permite encerramento controlado antes de forçar a parada.

### 10. Processos, terminal e logs

```powershell
docker run --rm -it ubuntu bash
docker exec mynginx ls
docker exec -it mynginx bash
docker exec -it mynginx sh
docker logs mynginx
docker logs -f mynginx
```

`-i` mantém a entrada padrão aberta; `-t` aloca um pseudoterminal. Bash precisa existir na imagem; `sh` é uma alternativa quando disponível. `exit` encerra a sessão atual: se ela for o processo principal, o container termina; se for um processo adicional de `exec`, o serviço principal pode continuar. Em modo detached, o terminal retorna ao usuário enquanto o processo principal continua ativo.

### 11. Publicação de portas e segurança

```text
Browser / curl --> localhost:8080 (host)
                 --> Docker port mapping
                 --> nginx:80 (container)
```

```powershell
docker run -d --name mynginx-web -p 127.0.0.1:8080:80 nginx
docker port mynginx-web
curl.exe http://localhost:8080
```

`HOST_PORT:CONTAINER_PORT` define a direção do mapeamento. `80/tcp` em `docker ps` não significa que a porta foi publicada no host. Por padrão, `-p 8080:80` publica em todas as interfaces; prefira `127.0.0.1` para testes exclusivamente locais. Não é possível acrescentar uma publicação de portas a um container existente com `docker start`; recrie-o, preservando antes os dados necessários.

### 12. Linux vs. PowerShell

| Linux | PowerShell | Finalidade |
|---|---|---|
| grep name | Select-String "name" | Filtrar texto |
| curl localhost:8080 | curl.exe http://localhost:8080 | Testar HTTP |
| ls | Get-ChildItem | Listar arquivos |
| cat | Get-Content | Ler arquivos |
| pwd | Get-Location | Diretório atual |
| clear | Clear-Host | Limpar terminal |
| touch file.txt | New-Item file.txt -ItemType File | Criar arquivo novo |
| rm file.txt | Remove-Item file.txt | Remover arquivo |

Equivalências de finalidade, não de todas as opções ou comportamentos. Comandos executados dentro de um container Linux usam o shell desse container, não o PowerShell do host.

```powershell
docker run --help | Select-String "name"
docker run --help | sls "name"
Get-Command curl
Get-Command curl.exe
(Invoke-WebRequest -Uri http://localhost:8080 -UseBasicParsing).Content
```

### 13. Troubleshooting — casos encontrados nas aulas

**Docker API inacessível:** erro `failed to connect to the docker API` com `dockerDesktopLinuxEngine`. Verificar se o Docker Desktop está aberto e se o Engine iniciou. A comunicação com o daemon foi observada posteriormente, mas a ação exata que resolveu o erro não foi confirmada.

```powershell
docker desktop start
docker desktop status
docker context ls
wsl -l -v
docker version
docker run hello-world
```

**grep não reconhecido:** o comando Unix não está disponível nativamente no PowerShell. Usar `docker run --help | Select-String "name"`.

**No such container:** os nomes `flamboyant_saha` e `nginx-server` não correspondiam ao container existente `mynginx`. Consultar `docker ps -a` e usar o nome correto.

```powershell
docker ps -a
docker exec -it mynginx bash
```

**Pull access denied for mynginx:** foi usado o nome do container como argumento de `docker run`. A imagem correta era `nginx`. Criar um novo container com nome distinto e porta disponível.

```powershell
docker run -d --name mynginx-web -p 127.0.0.1:8080:80 nginx
```

**curl: No se reconoce el prefijo URI:** no Windows PowerShell, `curl` pode ser alias de `Invoke-WebRequest`. Usar `curl.exe` com a URL completa ou `Invoke-WebRequest -Uri http://localhost:8080 -UseBasicParsing`.

Os diagnósticos e soluções são documentados como referência; nem todos os testes corrigidos tiveram sucesso confirmado.

### 14. Boas práticas e exercício de revisão

- Verificar o contexto e os containers antes de operações destrutivas.
- Preferir `stop` antes de `rm`; usar `-f` apenas quando necessário.
- Usar nomes descritivos, portas locais e `--rm` para tarefas descartáveis.
- Usar `logs` e `inspect` para diagnóstico; não depender de alterações manuais dentro do container para implantações reproduzíveis.

Exercício sugerido: criar um Nginx com nome `module02-lab`, publicar a porta local 8080 (se livre), validar HTTP, abrir um shell, sair, consultar logs, parar, iniciar novamente e remover somente o container do exercício. Explicar a diferença entre imagem e container, `run` e `exec`, `attach` e `logs`, `stop` e `rm`.

## Parte III — Referência completa da Docker CLI

Inventário baseado na saída de ajuda fornecida durante a primeira aula. Os nomes são preservados e as descrições traduzidas. Asteriscos identificam plugins da CLI nessa instalação; disponibilidade e opções variam conforme versão, plataforma e configuração. Consulte `docker --help` e `docker COMMAND --help` para confirmar a sintaxe local.


### Common Commands

| Comando / opção | Descrição |
|---|---|
| `run` | Criar e executar um novo container a partir de uma imagem. |
| `exec` | Executar um comando em um container ativo. |
| `ps` | Listar containers. |
| `build` | Construir uma imagem a partir de um Dockerfile. |
| `bake` | Construir a partir de um arquivo de configuração. |
| `pull` | Baixar uma imagem de um registry. |
| `push` | Enviar uma imagem a um registry. |
| `images` | Listar imagens. |
| `login` | Autenticar-se em um registry. |
| `logout` | Encerrar autenticação em um registry. |
| `search` | Buscar imagens no Docker Hub. |
| `version` | Exibir informações de versão do Docker. |
| `info` | Exibir informações gerais do sistema. |

### Management Commands

| Comando / opção | Descrição |
|---|---|
| `agent*` | Docker AI Agent Runner. |
| `ai*` | Agente de IA Docker (Ask Gordon). |
| `builder` | Gerenciar builds. |
| `buildx*` | Docker Buildx. |
| `checkpoint` | Gerenciar checkpoints. |
| `compose*` | Docker Compose. |
| `container` | Gerenciar containers. |
| `context` | Gerenciar contextos. |
| `debug*` | Obter um shell de depuração em imagens ou containers. |
| `desktop*` | Comandos do Docker Desktop. |
| `dhi*` | Gerenciar Docker Hardened Images. |
| `extension*` | Gerenciar extensões Docker. |
| `image` | Gerenciar imagens. |
| `init*` | Criar arquivos iniciais de Docker para um projeto. |
| `manifest` | Gerenciar manifests e listas de manifests de imagens. |
| `mcp*` | Plugin Docker MCP. |
| `model*` | Docker Model Runner. |
| `network` | Gerenciar redes. |
| `offload*` | Docker Offload. |
| `pass*` | Docker Pass Secrets Manager Plugin (beta). |
| `plugin` | Gerenciar plugins. |
| `scout*` | Docker Scout. |
| `system` | Gerenciar Docker. |
| `volume` | Gerenciar volumes. |

### Swarm Commands

| Comando / opção | Descrição |
|---|---|
| `config` | Gerenciar configurações Swarm. |
| `node` | Gerenciar nós Swarm. |
| `secret` | Gerenciar segredos Swarm. |
| `service` | Gerenciar serviços Swarm. |
| `stack` | Gerenciar stacks Swarm. |
| `swarm` | Gerenciar Swarm. |

### Commands

| Comando / opção | Descrição |
|---|---|
| `attach` | Conectar entrada, saída e erro padrão ao container ativo. |
| `commit` | Criar uma imagem a partir das alterações de um container. |
| `cp` | Copiar arquivos e pastas entre container e sistema local. |
| `create` | Criar um novo container. |
| `diff` | Inspecionar alterações no sistema de arquivos do container. |
| `events` | Receber eventos do servidor em tempo real. |
| `export` | Exportar o sistema de arquivos do container em TAR. |
| `history` | Exibir histórico de uma imagem. |
| `import` | Importar conteúdo TAR para criar uma imagem de sistema de arquivos. |
| `inspect` | Exibir informações detalhadas sobre objetos Docker. |
| `kill` | Enviar um sinal a containers ativos (SIGKILL por padrão). |
| `load` | Carregar imagem de um TAR ou da entrada padrão. |
| `logs` | Obter logs de um container. |
| `pause` | Pausar todos os processos de containers. |
| `port` | Listar mapeamentos de portas. |
| `rename` | Renomear um container. |
| `restart` | Reiniciar containers. |
| `rm` | Remover containers. |
| `rmi` | Remover imagens. |
| `save` | Salvar imagens em TAR (saída padrão por padrão). |
| `start` | Iniciar containers parados. |
| `stats` | Exibir uso de recursos dos containers em tempo real. |
| `stop` | Parar containers em execução. |
| `tag` | Criar uma tag de destino que referencia uma imagem de origem. |
| `top` | Exibir processos em execução no container. |
| `unpause` | Retomar processos pausados. |
| `update` | Atualizar configurações de containers. |
| `wait` | Aguardar a parada de containers e imprimir códigos de saída. |

### Global Options

| Comando / opção | Descrição |
|---|---|
| `--cloud string[="default"]` | Usar contexto cloud, provisionando se necessário; opcionalmente --cloud=NAME. |
| `--config string` | Diretório de configuração do cliente (ex.: %USERPROFILE%\.docker). |
| `-c, --context string` | Contexto para conexão ao daemon; sobrescreve DOCKER_HOST e o contexto padrão. |
| `-D, --debug` | Ativar modo debug. |
| `-H, --host string` | Socket do daemon para conexão. |
| `-l, --log-level string` | Nível de log: debug, info, warn, error, fatal; padrão info. |
| `--tls` | Usar TLS; implícito com --tlsverify. |
| `--tlscacert string` | Confiar apenas em certificados assinados pela CA indicada; padrão ca.pem no diretório .docker. |
| `--tlscert string` | Caminho do certificado TLS; padrão cert.pem no diretório .docker. |
| `--tlskey string` | Caminho da chave TLS; padrão key.pem no diretório .docker. |
| `--tlsverify` | Usar TLS e verificar o remoto. |
| `-v, --version` | Imprimir versão e sair. |

## Referências

- Resumo do capítulo Manipulando Containers — Full Cycle 4.0 (material fornecido durante os estudos).
- Docker CLI: https://docs.docker.com/reference/cli/docker/
- Docker run: https://docs.docker.com/reference/cli/docker/container/run/
- Publicação de portas: https://docs.docker.com/engine/network/port-publishing/
- Docker exec: https://docs.docker.com/reference/cli/docker/container/exec/
- Docker attach: https://docs.docker.com/reference/cli/docker/container/attach/
