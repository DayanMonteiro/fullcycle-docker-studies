# 03 — Volumes e Bind-Mounts

Full Cycle 4.0 | Docker na prática | 7 videoaulas (51min 23s) e resumo do capítulo.

Material de revisão em português, baseado no resumo oficial fornecido e nas explicações da mentoria. Os exemplos são adaptados para Windows PowerShell e Linux Bash; não representam transcrições integrais das aulas.

## 1. Persistência de dados em containers

O resumo oficial apresenta o OverlayFS como sistema de arquivos que sobrepõe camadas. As camadas da imagem são somente leitura; cada container possui sua própria camada gravável (Writable Layer). Containers podem compartilhar a imagem base sem compartilhar suas alterações. OverlayFS é uma implementação comum no Linux, não a única opção de armazenamento do Docker.

```text
Container A (RW)       Container B (RW)
        |                      |
        +--- Image layers -----+
                (RO)
```

Parar, iniciar ou reiniciar um container preserva sua camada gravável. Removê-lo elimina essa camada, mas não elimina automaticamente os dados em bind mounts ou volumes nomeados. Persistência é necessária para bancos de dados, uploads e outros dados de aplicação; logs também podem exigir armazenamento externo.

### Laboratório — Windows e Linux (mesmos comandos)

```bash
docker run -dit --name persistence-test ubuntu bash
docker exec persistence-test sh -c 'echo Learning Docker > /study.txt'
docker stop persistence-test
docker start persistence-test
docker exec persistence-test cat /study.txt
docker rm -f persistence-test
docker run -dit --name persistence-test ubuntu bash
docker exec persistence-test cat /study.txt
docker rm -f persistence-test
```

Resultado esperado: o primeiro `cat` funciona; o segundo falha porque o arquivo não existe na nova camada gravável.

## 2. Bind mounts vs Volumes

### Definição fornecida durante o estudo

**Bind mounts** e **volumes** **são dois mecanismos de armazenamento usados em contêineres (como Docker) para persistir dados ou compartilhar arquivos entre a máquina hospedeira (*host*) e o contêiner**. A principal diferença está em quem gerencia o caminho e o ciclo de vida: **bind mounts** apontam diretamente para uma pasta ou arquivo escolhido no *host*, enquanto **volumes** são criados e gerenciados pelo próprio motor de contêineres.

**O que são Bind Mounts**
- **Definição:** Montam diretamente um diretório ou arquivo específico do sistema de arquivos do *host* dentro do contêiner.
- **Gerenciamento:** Você define o caminho exato na máquina *host*, e o Docker não gerencia esse diretório.
- **Sincronização:** Alterações feitas no *host* aparecem no contêiner e vice-versa.
- **Uso comum:** Desenvolvimento local (para ver mudanças de código na hora sem reconstruir a imagem) e compartilhamento de arquivos de configuração.

**O que são Volumes**
- **Definição:** Espaços de armazenamento dedicados e gerenciados pela ferramenta de contêineres (como o Docker), fora da camada gravável temporária do contêiner.
- **Gerenciamento:** O próprio Docker cria, mantém e inspeciona o volume, sem depender de você escolher manualmente um caminho no *host*.
- **Isolamento e portabilidade:** Oferecem maior isolamento em relação à estrutura de pastas do *host* e podem usar *drivers* para nuvem ou rede.
- **Uso comum:** Dados gerenciados por aplicações em produção, como bancos de dados e arquivos enviados por usuários

### Complemento da mentoria

- Bind mount: eu gerencio o diretório; o Docker utiliza os arquivos. Alterações são bidirecionais se a montagem permitir escrita.
- Volume: o Docker gerencia o armazenamento; a aplicação utiliza os dados. A persistência depende de preservar o volume.
- Volumes desacoplam o caminho do host, mas não migram dados automaticamente nem garantem criptografia ou segurança. Administradores do host podem acessar os dados.
- Drivers podem oferecer armazenamento remoto, por exemplo NFS, EFS ou Azure File Storage, conforme configuração e suporte.
- Bind mounts são úteis para código React, Next.js e Go; volumes para PostgreSQL, MongoDB, uploads e caches de modelos de IA. A escolha depende da arquitetura. O desempenho depende do ambiente e sistema de arquivos.

```text
Bind mount: host directory <--> container path
Volume:     Docker storage <--> container path
```

## 3. Primeiro bind mount com -v

Sintaxe: `docker run -v HOST_PATH:CONTAINER_PATH IMAGE`. Execute os exemplos a partir da pasta do projeto, com a porta 8080 livre. Os nomes de containers são exemplos; use nomes livres ou remova apenas containers de laboratório que não precisa manter.

### Windows PowerShell

```powershell
New-Item -ItemType Directory -Force my_nginx_html
Set-Content -Encoding utf8 my_nginx_html/index.html '<h1>Hello Docker!</h1>'
docker run -d --name bind-nginx -p 8080:80 -v "${PWD}/my_nginx_html:/usr/share/nginx/html" nginx
curl.exe http://localhost:8080
Set-Content -Encoding utf8 my_nginx_html/index.html '<h1>Content Updated!</h1>'
curl.exe http://localhost:8080
```

### Linux Bash

```bash
mkdir -p my_nginx_html
echo '<h1>Hello Docker!</h1>' > my_nginx_html/index.html
docker run -d --name bind-nginx -p 8080:80 -v "$(pwd)/my_nginx_html:/usr/share/nginx/html" nginx
curl http://localhost:8080
echo '<h1>Content Updated!</h1>' > my_nginx_html/index.html
curl http://localhost:8080
```

Acesse também http://localhost:8080 no navegador. Alterações no host aparecem sem reconstruir a imagem. A montagem oculta os arquivos originais do diretório de destino enquanto estiver ativa.

### Remover e recriar — ambos os sistemas

```bash
docker inspect bind-nginx
docker rm -f bind-nginx
docker run -d --name plain-nginx -p 8080:80 nginx
```

A página padrão do Nginx aparece, pois o arquivo personalizado não está montado. O arquivo do host não foi perdido. Remova `plain-nginx` e execute novamente o comando de bind mount do seu sistema para recuperar a página personalizada.

```bash
docker rm -f plain-nginx
```

## 4. Montagem explícita com --mount

Sintaxe: `docker run --mount type=bind,source=HOST_PATH,target=CONTAINER_PATH IMAGE`.

### Windows PowerShell

```powershell
docker run -d --name mount-nginx -p 8080:80 --mount "type=bind,source=${PWD}/my_nginx_html,target=/usr/share/nginx/html" nginx
```

### Linux Bash

```bash
docker run -d --name mount-nginx -p 8080:80 --mount "type=bind,source=$(pwd)/my_nginx_html,target=/usr/share/nginx/html" nginx
```

Execute como alternativa ao exemplo anterior, liberando a porta primeiro. `-d` executa em segundo plano; `-p 8080:80` publica a porta 80 do container na porta 8080 do host. `source` é a origem e `target` o destino. `-v` é conciso; `--mount` é explícito. Por padrão, `-v` cria uma pasta de origem inexistente para bind mount; `--mount` falha se ela não existir. Para leitura apenas, use `:ro` com `-v` ou `,readonly` com `--mount`. Verifique permissões e compartilhamento de arquivos do Docker Desktop.

## 5. Criando e inspecionando volumes

### Windows e Linux (mesmos comandos)

```bash
docker volume create my_volume
docker volume ls
docker volume inspect my_volume
docker volume --help
```

Não é necessário estar em uma pasta específica: o volume pertence ao Docker Engine/contexto ativo, não ao projeto local.

Exemplo ilustrativo de inspeção (não é saída real da máquina):

```json
[
  {
    "CreatedAt": "2023-10-10T12:34:56Z",
    "Driver": "local",
    "Labels": {},
    "Mountpoint": "/var/lib/docker/volumes/my_volume/_data",
    "Name": "my_volume",
    "Options": {},
    "Scope": "local"
  }
]
```

Mountpoint: localização gerenciada pelo Engine; no Docker Desktop Linux é interna ao ambiente Linux, não uma pasta Windows comum. Driver: implementação de armazenamento. Labels: metadados. Options: opções do driver. Scope: escopo. CreatedAt: criação. Name: nome.

### Remoção (ambos os sistemas)

```bash
docker volume rm my_volume
docker volume prune
```

Atenção: comandos destrutivos. Execute somente quando não precisar dos dados. `rm` exige volume sem containers associados; `prune` remove volumes anônimos locais não utilizados por padrão nas versões atuais; `-a` inclui nomeados não utilizados. Não execute agora se for continuar os laboratórios.

## 6. Montagem de volumes e cópia de arquivos

### Montar volume — Windows e Linux

```bash
docker volume create my_volume
docker run -d --name volume-nginx -p 8081:80 -v my_volume:/usr/share/nginx/html nginx
```

Alternativa equivalente (não execute simultaneamente com a mesma porta/nome):

```bash
docker run -d --name volume-nginx -p 8081:80 --mount type=volume,source=my_volume,target=/usr/share/nginx/html nginx
```

Na aula também foi usada a porta 8080. Aqui usamos 8081, como no resumo oficial, para distinguir os laboratórios. Um volume vazio montado sobre arquivos existentes da imagem normalmente recebe esses arquivos por padrão; um volume não vazio oculta os arquivos originais.

### Host para container sem volume

Crie um container separado, sem montagem, em ambos os sistemas:

```bash
docker run -d --name copy-nginx -p 8082:80 nginx
```

Windows PowerShell:

```powershell
docker cp "${PWD}/my_nginx_html/index.html" copy-nginx:/usr/share/nginx/html/index.html
curl.exe http://localhost:8082
```

Linux Bash:

```bash
docker cp "$(pwd)/my_nginx_html/index.html" copy-nginx:/usr/share/nginx/html/index.html
curl http://localhost:8082
```

O arquivo fica na camada gravável do container. Ao remover `copy-nginx`, a cópia é perdida (o original do host permanece).

### Host para volume por meio do container

Windows PowerShell:

```powershell
docker cp "${PWD}/my_nginx_html/index.html" volume-nginx:/usr/share/nginx/html/index.html
curl.exe http://localhost:8081
```

Linux Bash:

```bash
docker cp "$(pwd)/my_nginx_html/index.html" volume-nginx:/usr/share/nginx/html/index.html
curl http://localhost:8081
```

O `docker cp` não aceita diretamente um nome de volume como destino. A cópia é feita para o caminho montado no container. O comando exige origem e destino; aceita nome ou ID de container. Não há sincronização contínua.

```text
Host file -- docker cp --> container path
                              |
                    mounted named volume
```

### Container para host e cópia de diretórios

Windows PowerShell:

```powershell
docker cp volume-nginx:/usr/share/nginx/html/index.html "${PWD}/index-copy.html"
docker cp "${PWD}/my_nginx_html/." volume-nginx:/usr/share/nginx/html/
```

Linux Bash:

```bash
docker cp volume-nginx:/usr/share/nginx/html/index.html "$(pwd)/index-copy.html"
docker cp "$(pwd)/my_nginx_html/." volume-nginx:/usr/share/nginx/html/
```

O sufixo `/.` copia o conteúdo do diretório. O diretório de destino deve existir quando necessário. Arquivos existentes podem ser sobrescritos.

### Reutilização e persistência — ambos os sistemas

```bash
docker rm -f volume-nginx
docker run -d --name volume-nginx -p 8081:80 -v my_volume:/usr/share/nginx/html nginx
docker run --rm -v my_volume:/data:ro busybox cat /data/index.html
```

Valide novamente com `curl.exe http://localhost:8081` (Windows) ou `curl http://localhost:8081` (Linux). O conteúdo permanece se o volume foi preservado. Dois containers podem montar o mesmo volume; a aplicação precisa coordenar escritas concorrentes.

## 7. Backup e restauração com BusyBox

BusyBox é uma imagem leve com utilitários Unix. O container temporário monta o volume em `/data` e uma pasta do host em `/backup`. `--rm` remove o container ao terminar, não o volume nomeado nem o backup no host.

### Backup — Windows PowerShell

```powershell
New-Item -ItemType Directory -Force backup_host
docker run --rm -v my_volume:/data:ro -v "${PWD}/backup_host:/backup" busybox tar czf /backup/backup.tar.gz /data
Get-ChildItem .\backup_host
```

### Backup — Linux Bash

```bash
mkdir -p backup_host
docker run --rm -v my_volume:/data:ro -v "$(pwd)/backup_host:/backup" busybox tar czf /backup/backup.tar.gz /data
ls -lh backup_host
```

O resumo oficial monta o diretório atual diretamente em `/backup`. Para reproduzir essa variante, substitua `${PWD}/backup_host` por `${PWD}` no Windows ou `$(pwd)/backup_host` por `$(pwd)` no Linux. O exemplo da aula utiliza `backup_host`. A montagem `:ro` na origem é uma proteção complementar.

```text
my_volume --> /data --> tar czf --> /backup --> host backup.tar.gz
```

### Parâmetros do tar

- `c`: cria arquivo; `x`: extrai; `z`: gzip; `f`: nome do arquivo; `t`: lista conteúdo; `-C`: muda diretório de trabalho.
- `tar czf /backup/backup.tar.gz /data` arquiva a pasta data. O tar normalmente remove a barra inicial dos nomes absolutos; a mensagem sobre isso não é necessariamente um erro.
- `tar xzf /backup/backup.tar.gz -C /` extrai a pasta data sob a raiz, atingindo o volume montado em `/data`.

### Inspecionar e restaurar — Windows PowerShell

```powershell
Test-Path "${PWD}/backup_host/backup.tar.gz"
docker run --rm -v "${PWD}/backup_host:/backup:ro" busybox tar tzf /backup/backup.tar.gz
docker run --rm -v my_volume:/data -v "${PWD}/backup_host:/backup:ro" busybox tar xzf /backup/backup.tar.gz -C /
```

### Inspecionar e restaurar — Linux Bash

```bash
test -f "$(pwd)/backup_host/backup.tar.gz"
docker run --rm -v "$(pwd)/backup_host:/backup:ro" busybox tar tzf /backup/backup.tar.gz
docker run --rm -v my_volume:/data -v "$(pwd)/backup_host:/backup:ro" busybox tar xzf /backup/backup.tar.gz -C /
```

Só prossiga se o arquivo existir e a listagem mostrar a estrutura esperada. Use arquivos de backup confiáveis. A restauração pode sobrescrever dados e não remove arquivos extras. Para um teste mais seguro, crie `my_volume_restore` e substitua `my_volume` no comando de restauração por esse nome.

### Validar — Windows e Linux

```bash
docker run --rm -v my_volume:/data:ro busybox ls -la /data
docker run --rm -v my_volume:/data:ro busybox cat /data/index.html
```

Se restaurou em `my_volume_restore`, valide esse volume. Em produção, interrompa escritores ou use mecanismos consistentes de snapshot/backup da aplicação. Para bancos de dados ativos, prefira ferramentas nativas de backup ou procedimentos oficialmente suportados; um tar simples não garante consistência. Proteja backups, mantenha cópias externas e teste a restauração.

## 8. Troubleshooting e revisão

- `docker: invalid reference format`: nos comandos de backup/restauração estudados, o argumento de montagem com `$(pwd)` sem aspas no PowerShell provavelmente foi interpretado incorretamente. Use `-v "${PWD}/backup_host:/backup"`; no Bash use `-v "$(pwd)/backup_host:/backup"`.
- `docker cp requires 2 arguments`: confira origem e destino; envolva caminhos com espaços em aspas. Windows: `Test-Path "${PWD}/my_nginx_html/index.html"`; Linux: `test -f "$(pwd)/my_nginx_html/index.html"`. Para localizar: Windows `Get-ChildItem -Recurse -Filter index.html`; Linux `find . -name index.html`.
- `curl.exec` não existe: o correto é `curl.exe` no Windows; no Linux, `curl`. Em Windows PowerShell, `curl` pode ser alias de `Invoke-WebRequest`.
- Porta ocupada: use `docker ps` e libere a porta ou escolha outra. Não remova containers de trabalho indiscriminadamente.
- Nome/ID inexistente: consulte `docker ps -a`; `docker cp` usa o container, não o nome da imagem ou volume.
- Montagem vazia: confirme o caminho do host e o destino com `docker inspect NOME_DO_CONTAINER`.

### Ajustes explícitos ao resumo oficial

O resumo usa em alguns títulos `-mount`, `v` e `-rm`; as flags executáveis corretas são `--mount`, `-v` e `--rm`. A criação de `~/my_nginx_html` e a montagem via diretório atual só coincidem quando o diretório atual é a home; os laboratórios usam uma única pasta de projeto para evitar essa inconsistência. A efemeridade se refere à camada gravável, não aos dados externos. Volumes não garantem segurança por si mesmos. Os comandos foram adaptados com aspas, nomes de containers e portas distintas; não são reprodução literal de todos os comandos oficiais.

### Perguntas de revisão

1. Por que parar um container não apaga seu Writable Layer?
2. Quando escolher bind mount em vez de volume?
3. Qual a diferença entre `-v` e `--mount`?
4. Por que `docker cp` pode gravar em um volume sem receber seu nome?
5. Por que o backup usa duas montagens e um container temporário?
6. Qual a relação entre a estrutura interna do tar e o destino de restauração?

### Referências técnicas complementares

- Docker — Storage: https://docs.docker.com/engine/storage/
- Docker — Bind mounts: https://docs.docker.com/engine/storage/bind-mounts/
- Docker — Volumes: https://docs.docker.com/engine/storage/volumes/
- Docker — cp: https://docs.docker.com/reference/cli/docker/container/cp/
- Docker — Storage drivers: https://docs.docker.com/engine/storage/drivers/

Referências sugeridas para consulta, não verificadas online nesta elaboração. Os resultados dos laboratórios são esperados, não confirmação de execução. Todas as aulas foram assistidas; avaliação final e validação prática permanecem pendentes.
