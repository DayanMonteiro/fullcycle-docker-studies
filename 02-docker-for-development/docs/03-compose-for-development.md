# Docker Compose para desenvolvimento

Full Cycle 4.0 | Docker para desenvolvimento | Módulo 03 (02.02.04)

Notas autorais de estudo e referência técnica. A sequência segue as 17 aulas da plataforma; a grade curricular em PDF divide o título da aula 04 em duas linhas numeradas e não informa sua duração. Os exemplos e recomendações abaixo são complementos técnicos, não transcrições das aulas. As versões das imagens reproduzem o contexto do laboratório quando indicado; para novos projetos, escolha versões mantidas e revise vulnerabilidades.

## 01 — Escolha do nome de arquivo Docker Compose

`compose.yaml` é o nome preferencial; `compose.yml`, `docker-compose.yaml` e `docker-compose.yml` também são reconhecidos. Arquivos personalizados permitem separar ambientes, mas devem ser selecionados explicitamente.

```bash
docker compose -f docker-compose.dev.yaml config
docker compose -f docker-compose.dev.yaml up -d
docker compose -f docker-compose.dev.yaml ps
```

`config` resolve a configuração, valida a estrutura e mostra o modelo efetivo. Cuidado: pode exibir valores sensíveis interpolados. Use `config -q` para validar sem imprimir o modelo.

## 02 — Build e context

```yaml
services:
  web:
    build:
      context: .
      dockerfile: Dockerfile.dev
```

O contexto delimita os arquivos disponíveis para COPY/ADD; o Dockerfile é localizado relativamente ao contexto. Use `.dockerignore` para excluir dependências locais, credenciais e artefatos desnecessários. `build` cria uma imagem; `image` identifica uma imagem a utilizar (ou nomear quando combinado com build).

```bash
docker compose -f docker-compose.dev.yaml build web
docker compose -f docker-compose.dev.yaml up -d --build
```

## 03 — CMD e Entrypoint no Docker Compose

`command` substitui o CMD da imagem; `entrypoint` substitui seu ENTRYPOINT. Um entrypoint não nulo também faz o Compose ignorar o CMD padrão da imagem. Prefira listas para argumentos explícitos.

```yaml
services:
  web:
    build: .
    # Override the image default command
    command: ["npm", "run", "start:dev"]
```

Se o CMD original chama `/start.sh` para instalar dependências, sobrescrevê-lo pode impedir essa preparação. Um comando que usa `tail -f /dev/null` mantém o container vivo, mas não inicia o servidor HTTP. Para sintaxe de shell, invoque explicitamente `sh -c` quando necessário.

## 04 — Organizando primeiros passos do projeto com Docker Compose

Exemplo complementar para uma aplicação Express com dependências instaladas na imagem ou pelo script de inicialização:

```yaml
services:
  web:
    build:
      context: .
      dockerfile: Dockerfile.dev
    ports:
      - "3000:3000"
    volumes:
      # Share source code without replacing Linux dependencies
      - .:/home/node/app
      - /home/node/app/node_modules
  db:
    image: mysql:8.0.30-debian
    environment:
      MYSQL_ROOT_PASSWORD: ${DB_ROOT_PASSWORD:?Set DB_ROOT_PASSWORD}
      MYSQL_DATABASE: my_database
    volumes:
      - mysql_data:/var/lib/mysql
volumes:
  mysql_data:
```

A montagem do código oculta o conteúdo original do diretório na imagem. O volume anônimo de node_modules evita misturar dependências do host com as do Linux; precisa estar gravável pelo usuário da aplicação. Um volume novo e vazio pode receber os arquivos existentes na imagem. Volumes antigos podem conter dependências desatualizadas. O banco não precisa publicar 3306 para comunicação interna.

## 05 — Definição de argumentos

```yaml
services:
  web:
    build:
      context: .
      dockerfile: Dockerfile.dev
      args:
        NODEMON_VERSION: ${NODEMON_VERSION:-3.1.7}
```

```dockerfile
ARG NODEMON_VERSION=3.1.7
RUN npm install -g nodemon@${NODEMON_VERSION}
```

ARG é parâmetro de build; não se torna automaticamente variável de runtime. Não use ARG para segredos: podem aparecer em metadados ou histórico. Use secrets de build quando necessário.

## 06 — Definição de variáveis de ambiente

`.env` fornece valores para interpolação do Compose; `env_file` injeta variáveis no container; `environment` também injeta e prevalece sobre `env_file` para a mesma chave. Não confunda o arquivo de interpolação com o ambiente efetivo da aplicação.

```yaml
services:
  web:
    env_file: .env
    environment:
      DB_HOST: db
      DB_DATABASE: my_database
```

```dotenv
# .env.example - copy to .env and provide local credentials
DB_USER=app_user
DB_PASSWORD=change-me
DB_ROOT_PASSWORD=change-me-root
```

Configure o usuário correspondente no MySQL (MYSQL_USER e MYSQL_PASSWORD na primeira inicialização). Não versione `.env` real. Variáveis de inicialização do MySQL não alteram automaticamente usuários de um banco já inicializado.

## 07 — Healthcheck e depends_on

```yaml
services:
  web:
    depends_on:
      db:
        condition: service_healthy
        restart: true
  db:
    image: mysql:8.0.30-debian
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 30s
      timeout: 5s
      retries: 5
      start_period: 10s
```

Fragmento ilustrativo: mantenha as variáveis do banco da configuração base. `start_period` é tolerância a falhas iniciais, não atraso obrigatório antes da primeira sondagem. `mysqladmin ping` verifica resposta do servidor, não autenticação nem schema. `service_started` não garante prontidão; `service_healthy` espera o healthcheck. `restart: true` dentro de depends_on trata reinícios/atualizações explícitos pelo Compose, não falhas espontâneas do container. Um estado unhealthy não reinicia automaticamente o serviço. A aplicação deve tolerar indisponibilidade posterior.

## 08 — Networks e host.docker.internal — parte 1

Serviços na mesma rede resolvem nomes pelo DNS interno do Docker. A aplicação usa `db:3306`, não `localhost:3306`. Para acessar um processo no host, Docker Desktop oferece `host.docker.internal`; no Docker Engine Linux, pode-se configurar o alias abaixo.

```yaml
services:
  web:
    extra_hosts:
      - "host.docker.internal:host-gateway"
```

O processo no host deve escutar em interface acessível ao container; firewall e regras de rede continuam relevantes. Para uma API em outro container na mesma rede, prefira `http://external-api:9000/products`.

## 09 — Networks e host.docker.internal — parte 2

```bash
docker network create my-external-network
docker network inspect my-external-network
```

```yaml
services:
  web:
    networks:
      - shared
  db:
    networks:
      - shared
networks:
  shared:
    name: my-external-network
    external: true
```

O projeto da API externa também precisa aderir à mesma rede. `external: true` referencia uma rede existente, não cria uma nova. O nome DNS depende do serviço/alias na rede. Evite aliases duplicados entre projetos. A API deve escutar em `0.0.0.0` dentro do container, não somente em localhost.

```bash
docker compose -f docker-compose.dev.yaml exec web curl http://external-api:9000/products
```

## 10 — Includes

```yaml
include:
  - ./external-api/docker-compose.external-api.yaml
services:
  web:
    build: .
```

`include` incorpora o modelo de outro arquivo ao projeto atual, preservando a resolução de caminhos relativos ao arquivo incluído por padrão. Não equivale a iniciar um segundo projeto independente. Evite nomes de recursos conflitantes. Se a API já estiver rodando como projeto separado, pare esse projeto antes de publicar a mesma porta pelo projeto principal.

```bash
docker compose -f external-api/docker-compose.external-api.yaml down
docker compose -f docker-compose.dev.yaml up -d
```

## 11 — Extends

Arquivo `docker-compose.common.yaml`:

```yaml
services:
  web:
    build:
      context: .
      dockerfile: Dockerfile.dev
    env_file: .env
    volumes:
      - .:/home/node/app
      - /home/node/app/node_modules
```

Arquivo principal (fragmento):

```yaml
services:
  web1:
    extends:
      file: docker-compose.common.yaml
      service: web
    ports: ["3000:3000"]
  web2:
    extends:
      file: docker-compose.common.yaml
      service: web
    ports: ["3001:3000"]
  nginx:
    image: nginx:1.19.10-alpine
    ports: ["4000:80"]
    depends_on:
      - web1
      - web2
    volumes:
      - type: bind
        source: ./.docker/nginx/nginx.conf
        target: /etc/nginx/nginx.conf
        read_only: true
        bind:
          create_host_path: false
```

`extends` reutiliza a configuração de um serviço; não importa automaticamente suas dependências, redes ou volumes nomeados. Declare os recursos referenciados no modelo final. As duas instâncias devem compartilhar rede com o Nginx. A versão antiga do Nginx acima é histórica, não recomendação para produção.

```nginx
events {}
http {
    upstream myapp {
        server web1:3000;
        server web2:3000;
    }
    server {
        listen 80;
        location / {
            proxy_pass http://myapp;
        }
    }
}
```

O Nginx distribui requisições por round robin por padrão. As portas internas são iguais; as publicadas são distintas. Para validar, faça cada instância responder com seu hostname e consulte a porta 4000 repetidamente. `depends_on` com service_started ajuda na resolução inicial, mas não garante prontidão HTTP.

```mermaid
flowchart TD
    H[Host :4000] --> N[NGINX :80]
    N --> W1[web1 :3000]
    N --> W2[web2 :3000]
    W1 --> DB[MySQL :3306]
    W2 --> DB
    W1 --> API[External API :9000]
    W2 --> API
    P[phpMyAdmin - debug] --> DB
```

## 12 — tmpfs

```yaml
services:
  db:
    image: mysql:8.0.30-debian
    # Disposable database storage for tests
    tmpfs:
      - /var/lib/mysql:size=512m
```

Fragmento para ambiente de testes, com as variáveis de inicialização do MySQL definidas à parte. tmpfs é um sistema de arquivos temporário baseado em memória do host Linux (ou VM Linux do Docker Desktop). Os dados desaparecem ao parar o container, mesmo sem removê-lo. Podem chegar ao disco via swap. O limite de tamanho não reserva toda a memória imediatamente. Dimensione para a carga real.

| Montagem | Uso | Após stop/start |
|---|---|---|
| Bind mount | Código e configuração | Preserva |
| Volume | Banco persistente | Preserva |
| tmpfs | Dados descartáveis | Perde |

```bash
docker run -d --name tmpfs-test --tmpfs /data alpine sleep 3600
docker exec tmpfs-test sh -c 'echo hello > /data/test.txt'
docker stop tmpfs-test
docker start tmpfs-test
docker exec tmpfs-test sh -c 'cat /data/test.txt'
docker rm -f tmpfs-test
```

O cat deve falhar após reiniciar. No Git Bash, prefixe o comando run com `MSYS_NO_PATHCONV=1` se houver conversão indevida de caminhos. Em testes de integração, inicialize schema e fixtures a cada ciclo. Não use tmpfs para dados que precisam sobreviver.

## 13 — Profiles

```yaml
services:
  phpmyadmin:
    image: phpmyadmin:5.2.1-apache
    profiles: [debug]
    environment:
      PMA_HOST: db
      PMA_PORT: 3306
    ports:
      - "127.0.0.1:8080:80"
    depends_on:
      db:
        condition: service_healthy
```

Serviços sem perfil são selecionados normalmente. Serviços com perfil são selecionados quando o perfil está ativo ou quando são explicitamente solicitados. O phpMyAdmin deve compartilhar rede com db. A porta local restringe exposição; use credenciais de laboratório e evite login root em aplicações reais.

```bash
docker compose -f docker-compose.dev.yaml --profile debug up -d
docker compose -f docker-compose.dev.yaml config --profiles
docker compose -f docker-compose.dev.yaml up -d phpmyadmin
docker compose -f docker-compose.dev.yaml --profile debug stop phpmyadmin
```

## 14 — Modo watch — parte 1

Compose Watch monitora arquivos e executa ações. `sync` copia mudanças para o container; `rebuild` reconstrói a imagem e recria o serviço; `sync+restart` sincroniza e reinicia o container. Não confunda sincronização com hot reload: o framework precisa detectar mudanças ou ser reiniciado. Evite sobrepor bind mount e Watch no mesmo destino.

```mermaid
flowchart TD
    A[File changed] --> B[Compose Watch]
    B -->|sync| C[Container filesystem]
    C --> D[Framework watcher]
    B -->|rebuild| E[New image and container]
    B -->|sync+restart| F[Sync then restart]
```

## 15 — Modo watch — parte 2

Exemplo complementar baseado no laboratório NestJS. O Dockerfile prepara o diretório com usuário não root; `procps` foi utilizado no laboratório para disponibilizar ferramentas de processos.

```dockerfile
FROM node:22.8.0-slim
RUN apt-get update && apt-get install -y --no-install-recommends procps \
    && rm -rf /var/lib/apt/lists/*
USER node
RUN mkdir -p /home/node/app
WORKDIR /home/node/app
COPY --chown=node:node package*.json ./
RUN npm ci
COPY --chown=node:node . .
CMD ["npm", "run", "start:dev"]
```

`npm ci` requer lockfile consistente. No exemplo original, utilizou-se npm install e command no Compose para substituir o CMD. O exemplo abaixo evita sincronizar dependências e arquivos que exigem rebuild.

```yaml
services:
  app:
    build: .
    ports: ["3002:3000"]
    develop:
      watch:
        - action: sync
          path: .
          target: /home/node/app
          ignore:
            - node_modules/
            - dist/
            - .git/
            - package.json
            - package-lock.json
            - Dockerfile
        - action: rebuild
          path: package.json
        - action: rebuild
          path: package-lock.json
        - action: rebuild
          path: Dockerfile
```

Inclua node_modules, dist, .git e arquivos de segredos no `.dockerignore` conforme o projeto. Watch também considera suas regras de exclusão. O usuário do container precisa poder escrever no destino; stat, mkdir e rmdir devem estar disponíveis. O servidor NestJS deve escutar em interface acessível. A porta 3002 é uma escolha complementar para evitar conflito com o laboratório Express.

```bash
docker compose -f docker-compose.watch.yaml up --watch
```

## 16 — Docker Compose override

Arquivo `compose.yaml`:

```yaml
services:
  app:
    image: node:22-slim
    environment:
      NODE_ENV: production
```

Arquivo `compose.override.yaml`:

```yaml
services:
  app:
    environment:
      NODE_ENV: development
    ports: ["3000:3000"]
```

```bash
docker compose -f compose.yaml -f compose.override.yaml config
```

Na descoberta padrão, Compose combina o arquivo base com o override convencional quando presente. Com nomes personalizados, informe os arquivos explicitamente. Mapeamentos são mesclados, escalares normalmente substituídos e listas podem ser combinadas; ports e volumes têm regras especiais de unicidade. `command` e `entrypoint` são substituídos, não concatenados. Caminhos relativos são resolvidos a partir do primeiro arquivo, salvo mecanismos específicos como include. Inspecione sempre o resultado com config. Tags `!reset` e `!override` permitem controlar o merge em versões compatíveis.

## 17 — Docker Compose project name

Precedência: `-p`, `COMPOSE_PROJECT_NAME`, `name:` no modelo (último name quando múltiplos arquivos), nome do diretório do projeto, nome do diretório atual quando não há arquivo especificado.

```bash
docker compose -p myapp-dev -f docker-compose.dev.yaml up -d
docker compose -p myapp-dev -f docker-compose.dev.yaml ps
docker compose ls
```

Projetos diferentes normalmente recebem containers, redes e volumes nomeados distintos. Portas do host, redes externas e recursos com nome explícito podem continuar compartilhados. Use o mesmo nome e arquivos ao parar ou remover um projeto.

## Troubleshooting — consulta rápida

| Sintoma | Diagnóstico e ação |
|---|---|
| ports must be an array | Use lista YAML: `- "3000:3000"`, com espaço após hífen. |
| networks.phpmyadmin additional properties | Serviço foi colocado sob networks; mova para services. |
| extra-hosts false schema | A chave correta é extra_hosts. |
| undefined network | Declare a rede no nível superior e crie-a se external. |
| ENOTFOUND / fetch failed | Confira DNS, redes comuns e causa interna da exceção. |
| ECONNREFUSED | Confira processo, porta e interface de escuta. |
| npm ENOENT package.json | Confira WORKDIR, COPY e bind mount. |
| Cannot find module express | Confira instalação, volume de dependências e permissões. |
| PUBLIC_KEY_RETRIEVAL_NOT_ALLOWED | Confira autenticação mysql2; prefira TLS verificado ou chave confiável. Não habilite recuperação insegura indiscriminadamente. |
| not a directory | Confira se origem e destino são ambos arquivos ou ambos diretórios. |
| host not found in upstream | Confira rede comum, nomes e ordem de inicialização. |
| localhost:8080 indisponível | Ative debug e confira ps/logs do phpMyAdmin. |
| port is already allocated | Identifique quem publica a porta; pare somente o serviço conflitante ou remapeie. |

```bash
docker compose -f docker-compose.dev.yaml config -q
docker compose -f docker-compose.dev.yaml ps -a
docker compose -f docker-compose.dev.yaml logs --tail=100
docker ps --filter publish=3000
ls -ld .docker/nginx/nginx.conf
docker compose -f docker-compose.dev.yaml exec nginx nginx -t
```

Um bind mount curto pode criar um diretório quando a origem não existe. Se nginx.conf virou diretório vazio, remova com rmdir e coloque o arquivo correto no caminho; prefira create_host_path: false. Não use rm -rf sem verificar o conteúdo. Containers órfãos podem ser removidos com `up -d --remove-orphans` após verificar se pertencem ao projeto e não são necessários. `down -v` remove volumes associados e pode apagar dados; não é uma correção genérica.

## Desafio complementar

Monte um ambiente Express ou NestJS com banco persistente, perfil debug para phpMyAdmin e configuração separada de testes com tmpfs. Adicione healthcheck HTTP, dependências e Watch. Valide DNS interno, inicialização, sincronização de código, rebuild após alteração do lockfile e perda de dados apenas no ambiente descartável. Documente os resultados e as decisões. Para testar dois projetos simultaneamente, use nomes e portas distintas. Os exemplos deste documento são fragmentos didáticos; combine-os conscientemente e valide antes de executar.

## Referências oficiais

- https://docs.docker.com/compose/compose-file/
- https://docs.docker.com/compose/how-tos/multiple-compose-files/
- https://docs.docker.com/compose/how-tos/startup-order/
- https://docs.docker.com/compose/how-tos/networking/
- https://docs.docker.com/compose/how-tos/profiles/
- https://docs.docker.com/compose/how-tos/file-watch/
- https://docs.docker.com/compose/how-tos/project-name/
- https://docs.docker.com/engine/storage/tmpfs/
- https://docs.docker.com/engine/storage/bind-mounts/
- https://docs.docker.com/compose/how-tos/environment-variables/
- https://nginx.org/en/docs/http/ngx_http_upstream_module.html
