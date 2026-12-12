# 08 — Docker Compose

Full Cycle 4.0 | Docker na prática | 02.01.08 | Dezembro de 2026

## Parte I — Resumo oficial organizado

### 1. Introdução ao Docker Compose
Docker Compose define e executa aplicações multicontainer usando YAML. O resumo apresenta a V1 (2014, comando separado `docker-compose`) e V2+ integrada à CLI (`docker compose`). Benefícios: simplicidade, reprodutibilidade e escalonamento de serviços. Não substitui um orquestrador distribuído de produção.

```mermaid
flowchart TD
 A[compose.yaml] --> B[docker compose up -d]
 B --> C[Node.js]
 B --> D[Nginx]
 B --> E[MongoDB]
 E --> F[(Named volume)]
```

### 2. Criando os primeiros serviços
Estrutura do exemplo: `node/` contém Dockerfile, index.js, package.json, .env e .dockerignore; `nginx-html/` contém index.html. O MongoDB é o terceiro serviço, introduzido na seção seguinte.

```javascript
const mongoose = require("mongoose");
// Connect using the Compose service hostname.
mongoose
  .connect("mongodb://mongo:27017/test")
  .then(() => console.log("Connected to MongoDB!"))
  .catch((err) => console.log(err));
```

```dockerfile
FROM node:lts-alpine
WORKDIR /app
COPY package*.json .
RUN npm install
COPY . .
CMD ["node", "index.js"]
```

```html
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Nginx Container</title>
</head>
<body>
    Hello World
</body>
</html>
```

`build.context` define os arquivos disponíveis para o build; `dockerfile` identifica o Dockerfile relativo ao contexto. Nginx usa `image: nginx:latest` e `ports: ["8080:80"]`. A montagem do HTML é necessária para servir o arquivo local. O exemplo oficial usa npm install; com lockfile consistente, npm ci é preferível para builds reproduzíveis.

### 3. Dependências e healthchecks
`depends_on` com `condition: service_healthy` aguarda a saúde inicial do MongoDB. O teste usa mongosh e db.adminCommand('ping'), com intervalo 5s, timeout 5s, 5 tentativas e período inicial 10s. Falhas durante o período inicial normalmente não contam, exceto após um teste bem-sucedido. O teste não garante todas as operações da aplicação nem reconexão posterior.

```mermaid
flowchart TD
 A[MongoDB starts] --> B[Healthcheck ping]
 B -->|success| C[healthy]
 B -->|repeated failures| D[unhealthy]
 C --> E[Node.js starts]
```

### 4. Volumes e bind mounts
O volume `mongo_data:/data/db` guarda os arquivos do MongoDB fora da camada gravável do container. Deve ser declarado na raiz em `volumes`. O bind mount `./node:/app` compartilha o diretório local com o container. O Nginx usa `./nginx-html:/usr/share/nginx/html`.

```mermaid
flowchart LR
 A[Host ./node] <-->|bind mount| B[Node /app]
 C[(Docker mongo_data)] <-->|named volume| D[Mongo /data/db]
```

### 5. Variáveis de ambiente e env_file
O resumo define `MY_VAR=123456` em environment e usa `./node/.env` com `API_KEY=abcdef12345` (valor didático fictício). env_file injeta variáveis no container; environment prevalece para a mesma chave. O arquivo .env usado para interpolação do Compose não injeta automaticamente todas as variáveis. Arquivos .env não são um mecanismo de proteção de segredos por si só.

```mermaid
flowchart TD
 A[env_file: MY_VAR=123456] --> C[Container environment]
 B[environment: MY_VAR=789] -->|overrides| C
 C --> D[process.env.MY_VAR = 789]
```

### 6. Redes personalizadas
Node.js conecta-se a backend e db-net; MongoDB somente a db-net; Nginx somente a frontend. O DNS interno resolve o nome mongo na rede compartilhada. Nginx não alcança diretamente Node ou Mongo por essas redes. Para proxy reverso, seria necessário compartilhar uma rede e configurar o proxy.

### 7. extra_hosts
`extra_hosts: ["host.docker.internal:host-gateway"]` adiciona um mapeamento em /etc/hosts. No Docker Desktop o hostname normalmente já existe; no Linux nativo o mapeamento explícito é útil. O serviço no host deve escutar em endereço acessível e permitir a conexão no firewall. Não confundir com localhost do container.

### 8. Compose Watch
`develop.watch` monitora arquivos locais. `sync` copia alterações sem reiniciar; `rebuild` reconstrói a imagem e recria o serviço; `sync+restart` copia e reinicia. `docker compose watch` ou `docker compose up --watch` ativa o monitoramento. HMR é responsabilidade da aplicação (Next.js, Vite, Nodemon etc.), não do Compose.

```mermaid
flowchart TD
 A[Save file in VS Code] --> B[Compose Watch]
 B -->|other files| C[sync]
 B -->|package.json| D[rebuild]
 B -->|index.js| E[sync+restart]
 C --> F[Copy files]
 D --> G[New image and container]
 E --> H[Copy and restart]
```

### 9. YAML completo — versão comentada e corrigida
A estrutura segue o resumo oficial e o YAML compartilhado durante a aula. Correções do mentor: ignore relativo a ./node; exclusão de package.json e index.js da regra geral para evitar sobreposição. A regra adicional de package-lock.json é apresentada depois, não aplicada aqui.

```yaml
# Define all application services.
services:
  # Node.js development service using a bind mount.
  nodeapp:
    # Configure the image build.
    build:
      # Use the local Node.js directory as build context.
      context: ./node
      # Select the Dockerfile relative to the context.
      dockerfile: Dockerfile
    # Declare startup dependencies.
    depends_on:
      # Depend on the MongoDB service.
      mongo:
        # Wait for a successful healthcheck.
        condition: service_healthy
    # Inject environment variables into the container.
    environment:
      # Read through process.env.MY_VAR.
      - MY_VAR=123456
    # Load additional environment variables from a file.
    env_file:
      # Resolve the file relative to the Compose file.
      - ./node/.env
    # Configure storage mounts.
    volumes:
      # Share local source files with /app.
      - ./node:/app
    # Attach the service to custom networks.
    networks:
      # Backend service communication.
      - backend
      # Database communication and DNS resolution.
      - db-net
    # Add custom hostname mappings.
    extra_hosts:
      # Resolve the Docker host gateway by name.
      - "host.docker.internal:host-gateway"

  # Separate development service using Compose Watch.
  nodeapp-watch:
    # Build the same application from source.
    build:
      # Select the Node.js build context.
      context: ./node
      # Select the Dockerfile.
      dockerfile: Dockerfile
    # Declare startup dependencies.
    depends_on:
      # Require MongoDB.
      mongo:
        # Wait for MongoDB to become healthy.
        condition: service_healthy
    # Configure development-specific behavior.
    develop:
      # Define file monitoring rules.
      watch:
        # Monitor the local source directory.
        - path: ./node
          # Copy changes into the container application directory.
          target: /app
          # Synchronize without rebuilding or restarting.
          action: sync
          # Exclude paths relative to ./node.
          ignore:
            # Avoid copying host-installed dependencies.
            - node_modules/
            # Use the dedicated rebuild rule instead.
            - package.json
            # Use the dedicated restart rule instead.
            - index.js
        # Monitor the dependency manifest.
        - path: ./node/package.json
          # Rebuild the image and recreate the service.
          action: rebuild
        # Monitor the application entry point.
        - path: ./node/index.js
          # Set the destination file inside the container.
          target: /app/index.js
          # Copy the file and restart the service.
          action: sync+restart
    # Attach the service to custom networks.
    networks:
      # Backend network.
      - backend
      # Shared database network; required for mongo DNS.
      - db-net

  # Static web server.
  nginx:
    # Use the official Nginx image and latest tag.
    image: nginx:latest
    # Publish container ports on the host.
    ports:
      # Map host port 8080 to container port 80.
      - "8080:80"
    # Configure storage mounts.
    volumes:
      # Serve local static HTML files.
      - ./nginx-html:/usr/share/nginx/html
    # Attach to the frontend network only.
    networks:
      - frontend

  # MongoDB database service.
  mongo:
    # Use the official MongoDB image and latest tag.
    image: mongo:latest
    # Define the container healthcheck.
    healthcheck:
      # Run a database ping using mongosh.
      test: ["CMD", "mongosh", "--eval", "db.adminCommand('ping')"]
      # Set the check interval.
      interval: 5s
      # Set the consecutive failure threshold.
      retries: 5
      # Allow an initial startup grace period.
      start_period: 10s
      # Limit the duration of each check.
      timeout: 5s
    # Configure persistent database storage.
    volumes:
      # Mount the Docker-managed named volume.
      - mongo_data:/data/db
    # Attach only to the database network.
    networks:
      - db-net

# Declare project-managed named volumes.
volumes:
  # Persist MongoDB files across container recreation.
  mongo_data:

# Declare project-managed custom networks.
networks:
  # Database communication.
  db-net:
  # Backend communication.
  backend:
  # Frontend communication.
  frontend:
```

```mermaid
flowchart TD
 H[Host localhost:8080] --> N[Nginx / frontend]
 A[Nodeapp / backend + db-net] --> M[Mongo / db-net]
 W[Nodeapp-watch / backend + db-net] --> M
 M --> V[(mongo_data)]
```

## Parte II — Interações e troubleshooting

### 10. Primeiros serviços e DNS interno
Na prática, docker compose up -d criou docker-compose_default e os containers nginx e mongo. docker compose ps mostrou portas internas 80/tcp e 27017/tcp, ainda não publicadas. Dentro do Nginx, apt update e apt install iputils-ping instalaram ping; avisos debconf de fallback não impediram a instalação. ping mongo resolveu 172.21.0.3, com 26 pacotes enviados e recebidos, 0% de perda. Ctrl+C encerrou o ping contínuo. ICMP não prova que o banco aceita conexões. Instalação manual desaparece na recriação.

```bash
docker compose up -d
docker compose ps
docker compose exec nginx bash
# Inside the container:
apt update
apt install iputils-ping
ping -c 4 mongo
exit
```

### 11. Dependência sem healthcheck
Erro observado: `dependency failed to start: container docker-compose-mongo-1 has no healthcheck configured`. O nodeapp exigia service_healthy, mas mongo não tinha healthcheck. A correção foi adicionar o bloco mostrado no YAML completo. Depois, MongoDB ficou healthy e Node iniciou. Isso não confirma conexão da aplicação com o banco. service_started aguarda início; service_completed_successfully aguarda conclusão bem-sucedida de tarefa; service_healthy aguarda saúde. Unhealthy não implica reinício automático. Aplicações precisam lidar com falhas e reconexão.

### 12. Volume indefinido e diferença de dois caracteres
Erro observado: `service "mongo" refers to undefined volume mongo_data: invalid compose project`. O volume estava referenciado no serviço, mas a declaração global estava comentada. Até docker compose down valida o YAML. Descomentar a declaração resolveu: docker-compose_mongo_data foi criado, mongo healthy e os três serviços iniciaram.

```yaml
# Named volume: declare at the root as well.
volumes:
  - mongo_data:/data/db
# Alternative bind mount: no root declaration required.
# - ./mongo_data:/data/db
```

O professor usava ./mongo_data, por isso aparecia uma pasta com arquivos WiredTiger no VS Code. O volume nomeado fica no armazenamento gerenciado pelo Docker, no backend Linux do Desktop, normalmente /var/lib/docker/volumes/docker-compose_mongo_data/_data. Trocar o mount não migra dados. docker compose down preserva volumes nomeados; down -v remove os volumes do projeto (não externos). Para banco local no Desktop, prefira volume nomeado. Bind mount é útil para a demonstração; a criação dessa pasta e a persistência após recriação não foram confirmadas.

```bash
docker compose config -q
docker compose down
docker compose up -d
docker volume ls
docker volume inspect docker-compose_mongo_data
```

```gitignore
# MongoDB local database files
/01-docker-in-practice/docker-compose/mongo_data/
```

### 13. Variáveis e segurança
Exemplo complementar: se node/.env contém MY_VAR=123456 e environment contém MY_VAR=789, process.env.MY_VAR retorna a string "789". docker compose restart não atualiza o ambiente configurado; use up -d para recriar quando necessário. docker compose config pode mostrar valores sensíveis: não compartilhe a saída sem revisar. Exclua .env do Git e do contexto de build, use .env.example fictício e mecanismos de secrets em produção.

```bash
docker compose exec nodeapp printenv MY_VAR
docker compose up -d
```

### 14. ENOTFOUND mongo durante Compose Watch
Erro observado: `MongooseServerSelectionError: getaddrinfo ENOTFOUND mongo`. O YAML confirmou que networks de nodeapp-watch estava comentado, deixando-o na rede default, enquanto mongo estava apenas em db-net. depends_on não conecta redes. A solução foi descomentar backend e db-net; apenas db-net é necessária para o banco. A execução bem-sucedida ainda não foi confirmada.

```mermaid
flowchart TD
 A[nodeapp-watch / default] -. ENOTFOUND .-> B[mongo / db-net]
 C[nodeapp-watch / db-net] -->|mongo:27017| B
```

```bash
docker compose config -q
docker compose up -d
docker compose ps -a
docker network ls
docker network inspect docker-compose_db-net
docker compose logs --since 30s nodeapp-watch
```

ENOTFOUND = resolução de nome falhou; ECONNREFUSED = conexão recusada; ETIMEDOUT = tempo limite; Authentication failed = autenticação falhou. Resultado esperado, não observado: Connected to MongoDB!

### 15. Bind Mount vs Compose Watch
Bind mount compartilha o diretório diretamente, em ambas as direções se gravável. Watch copia alterações do host para o container segundo regras, sem sincronização reversa. Watch pode ignorar dependências locais, reconstruir e reiniciar; bind mount não faz isso por si só. Evite usar ambos sobre o mesmo destino. Bind mount de /app pode ocultar node_modules instalado na imagem; um volume separado para /app/node_modules pode ajudar. No Watch, o destino deve ser gravável pelo usuário do container.

```mermaid
flowchart LR
 A[Host files] <-->|bind mount| B[Container A]
 C[Host files] --> D[Watch rules]
 D --> E[Container B]
```

Complemento: monitorar também package-lock.json com rebuild e excluí-lo do sync geral. Use .dockerignore para node_modules e .env; padrões de .dockerignore também influenciam o Watch. Fixar versões de imagens melhora previsibilidade. O exemplo didático não configura autenticação MongoDB; não exponha esse banco à internet.

### 16. Comandos de referência
Os comandos abaixo funcionam em Git Bash, PowerShell e Linux, salvo indicação explícita. Execute na pasta do Compose. Nomes de redes e containers dependem do nome do projeto.

```bash
# Validate configuration without printing secrets.
docker compose config -q
# Build all services or one service.
docker compose build
docker compose build nodeapp
docker compose build --no-cache nodeapp
# Start or apply configuration changes.
docker compose up -d
docker compose up -d --build nodeapp
docker compose up -d --no-deps nginx
# Inspect status and images.
docker compose ps -a
docker compose images
# Inspect logs and health.
docker compose logs mongo
docker compose logs -f nodeapp
docker compose logs --since 30s nodeapp-watch
docker inspect --format='{{json .State.Health}}' docker-compose-mongo-1
# Inspect networks.
docker network ls
docker network inspect docker-compose_db-net
docker inspect --format='{{json .NetworkSettings.Networks}}' docker-compose-nodeapp-1
# Resolve the host using Node.js.
docker compose exec nodeapp node -e "require('dns').lookup('host.docker.internal', console.log)"
# Start development monitoring.
docker compose up --watch
docker compose watch nodeapp-watch
# Stop services and preserve named volumes.
docker compose down
# WARNING: delete project volumes and database data.
docker compose down -v
```

```bash
# Git Bash: prevent MSYS path conversion.
MSYS_NO_PATHCONV=1 docker compose exec nodeapp cat /etc/hosts
# Linux Bash or PowerShell:
docker compose exec nodeapp cat /etc/hosts
```

### 17. Aplicações profissionais e exercícios propostos
Em e-commerce, Next.js pode consumir uma API Go ou Node.js, com PostgreSQL/MongoDB, Redis e serviço Python de IA. Compose facilita ambientes locais reproduzíveis; Kubernetes e CI/CD tratam necessidades adicionais de produção. Segmentar redes reduz acesso desnecessário, mas não substitui autenticação e autorização.

Exercícios ainda não avaliados: (1) inserir um documento no MongoDB, recriar containers e verificar persistência; (2) reproduzir ENOTFOUND removendo a rede do Watch e corrigir; (3) testar precedência de environment e env_file; (4) alterar index.js e package.json e observar ações distintas do Watch; (5) explicar por que healthcheck não substitui retry da aplicação. Não executar down -v com dados importantes.

### 18. Registro de progresso
Aulas 01–09 confirmadas como assistidas (55min19s de 1h17min03s). Aula 10 em andamento no último registro explícito; 11 e resumo ainda sem confirmação. O envio do resumo não equivale a conclusão. Evidências práticas: DNS nginx/mongo, volume nomeado criado, Mongo healthy e serviços iniciados. Correção de rede Watch identificada no YAML, execução não validada. Avaliações teóricas e consolidação pendentes.

### 19. Referências complementares
- [Docker Compose](https://docs.docker.com/compose/)
- [Compose Watch](https://docs.docker.com/compose/how-tos/file-watch/)
- [Networking](https://docs.docker.com/compose/how-tos/networking/)
- [Startup order](https://docs.docker.com/compose/how-tos/startup-order/)
- [Environment variables](https://docs.docker.com/compose/how-tos/environment-variables/)
- [Volumes](https://docs.docker.com/engine/storage/volumes/)

Fonte principal: resumo oficial fornecido pelo estudante e interações do módulo 02.01.08. Referências complementares indicadas para consulta, não verificadas online nesta elaboração.
