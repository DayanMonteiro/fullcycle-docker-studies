# 07 — Docker Networking

Full Cycle 4.0 | Docker na prática | 02.01.07 | 10–11/12/2026

## Parte I — Resumo oficial (síntese organizada)

### 1. Introdução ao Docker Networking

Docker oferece mecanismos para conectar containers entre si e ao mundo externo, fundamentais para aplicações distribuídas e escaláveis.

### 2. Conceitos básicos de rede

Bridge é a rede padrão para containers independentes. Redes bridge personalizadas oferecem DNS por nome e isolamento entre redes. Host reduz a separação de rede; no Linux nativo compartilha o namespace de rede do host. O resumo recomenda bridge para compatibilidade com Windows e macOS. Interfaces virtuais e IPs privados são características do modo bridge, não de todos os drivers.

### 3. Comunicação entre containers na mesma rede

O exemplo oficial usa Node.js, Mongoose e MongoDB. A aplicação resolve `db` na rede personalizada e conecta à porta 27017.

`index.js`:

```javascript
const mongoose = require("mongoose");

// Connect using the database container name.
mongoose
  .connect("mongodb://db:27017/test")
  .then(() => console.log("Connected to MongoDB"))
  .catch((err) => console.log(err));
```

`Dockerfile` (instruções do resumo):

```dockerfile
FROM node:lts-alpine
WORKDIR /app
COPY package*.json .
RUN npm install
COPY . .
CMD ["node", "index.js"]
```

`.dockerignore`:

```text
node_modules
```

Preparação complementar: em um projeto novo, execute `npm init -y` e `npm install mongoose` antes do build. Use nomes livres; não recrie bancos com dados importantes.

```bash
# Build and start both services on a shared network.
docker build -t mynode_app_network .
docker network create app-network
docker run -d --name db --network app-network mongo:latest
docker run -d --name app --network app-network mynode_app_network
docker logs app
```

Resultado esperado: `Connected to MongoDB`. A conexão não exige publicar 27017 no host.

```mermaid
flowchart LR
  subgraph N[app-network]
    A[Node.js app] -->|db:27017| B[MongoDB db]
  end
```

### 4. Comunicação entre containers e host

O resumo apresenta `host.docker.internal` e o valor especial `host-gateway`, disponível desde Docker Engine 20.10. O exemplo oficial usa `app_host.js`:

```javascript
const express = require("express");
const app = express();

// Return a response from the host application.
app.get("/", (req, res) => {
  res.send("Hello from the Host");
});

// Listen on all IPv4 interfaces.
app.listen(3000, "0.0.0.0", () => {
  console.log("App listening on port 3000");
});
```

```bash
# Install the dependency and start the host server.
npm install express
node app_host.js
# In another terminal:
curl http://localhost:3000
```

O resumo propõe iniciar Nginx com uma entrada explícita em /etc/hosts:

```bash
docker run -d --name nginx --add-host=host.docker.internal:host-gateway nginx
```

O texto oficial usa `docker exec -it mynginx sh`, embora tenha criado `nginx`. Correção: use o nome real. O curl precisa existir na imagem.

```bash
docker exec -it nginx sh
# Inside the container:
curl http://host.docker.internal:3000
exit
# Back on the host:
docker network inspect bridge
```

O retorno coerente com app_host.js é `Hello from the Host`, não `Hello World` como consta no resumo. No Docker Desktop prefira inicialmente o hostname automático, sem --add-host. A Parte II detalha a diferença.

### 5. Múltiplas redes e isolamento

O resumo propõe separar aplicação e banco, observar a falha e conectar a aplicação à rede do banco. Exemplo para ambiente limpo, independente do anterior:

```bash
docker network create backend-net
docker network create db-net
docker run -d --name db --network db-net mongo:latest
docker run -d --name app --network backend-net mynode_app_network
docker logs app
docker network connect db-net app
# If the process exited, start it again.
docker start app
docker logs --since 30s app
```

A conexão à rede não reinicia processos. Se a aplicação continua ativa mas não tenta reconectar, reinicie-a. A segmentação reduz acesso inadvertido, mas não substitui autenticação, TLS e políticas de segurança.

### 6. Bridge vs. Host

Bridge é a opção recomendada para isolamento e compatibilidade. Host pode reduzir overhead no Linux nativo, mas não garante ganho de desempenho e não concede privilégios automaticamente. Portas publicadas com -p são ignoradas no modo host. O exemplo oficial é `docker run -d --network host mynode_app_network`; isso não garante acesso ao MongoDB pelo nome db, pois o container não participa da rede bridge personalizada. Docker Desktop oferece host networking opcional desde 4.34, com limitações TCP/UDP.

## Parte II — Revisão do mentor e laboratório real

### Aula 01 — Introdução a Network

Uma rede permite comunicação entre processos distribuídos. Namespace de rede separa interfaces, rotas e portas; bridge conecta interfaces virtuais. DNS resolve nomes; TCP estabelece comunicação com a porta do serviço. IPAM administra sub-redes e endereços. O driver none mantém apenas loopback; overlay é destinado a redes distribuídas entre hosts (complemento, não exercitado).

| Driver | Uso | DNS por nome |
|---|---|---|
| bridge padrão | Containers locais | Não automático por nome de container |
| bridge personalizada | Serviços locais segmentados | Sim |
| host | Acesso à rede do host | Não é DNS de uma bridge personalizada |
| none | Sem conectividade externa | Não |

### Aula 02 — Rede bridge na prática

```bash
docker network ls
docker network create my-network
docker run -d --name web --network my-network nginx
docker run -d --name db --network my-network mongo
docker ps -a
docker network inspect my-network
docker inspect --format='{{json .NetworkSettings.Networks}}' web
```

Erros reais: `--network --my-network` procurou uma rede chamada --my-network; `--network mynetwork` omitiu o hífen. A criação deixou containers em estado Created, reservando seus nomes. Verifique `docker ps -a`; remova somente o container descartável que falhou (`docker rm web` ou `docker rm db`) antes de repetir. Não use -f indiscriminadamente. Nginx e MongoDB na mesma rede não significa que Nginx esteja configurado para consultar o banco.

### Aula 03 — Node.js e MongoDB

Diretório: `01-docker-in-practice/mynode_network`. Dependência registrada: mongoose ^9.13.4, CommonJS. O código inicial continha a opção antiga useNewUrlParser (também houve uma grafia useNewUrlParse). O log real foi `MongoParseError: option usenewurlparser is not supported`. Remover a opção resolveu o erro; versões modernas do Mongoose não precisam dela.

```bash
# Recreate the disposable application after rebuilding its image.
docker rm appnode
docker build -t mynode_app_network:latest .
docker run -d --name appnode --network my-network mynode_app_network:latest
docker ps
docker logs appnode
```

Resultado observado: `Connected to MongoDB`. Build reutilizou cache das dependências e executou COPY do código. Não houve validação CRUD. localhost dentro de um container bridge aponta para ele mesmo, não para db.

Complemento recomendado (não aplicado): usar `COPY package*.json ./` e `RUN npm ci` quando houver lockfile consistente; ignorar node_modules/, .git, npm-debug.log*, .env e .env.*. Parametrizar a URI:

```javascript
const mongoose = require("mongoose");
const mongoUri = process.env.MONGO_URI || "mongodb://db:27017/test";

// Fail explicitly if the initial connection cannot be established.
mongoose.connect(mongoUri)
  .then(() => console.log("Connected to MongoDB"))
  .catch((error) => {
    console.error("MongoDB connection failed:", error);
    process.exit(1);
  });
```

### Aula 04 — Containers em múltiplas networks

Foram criadas backend-net e db-net. Os nomes db e app já estavam reservados. O banco existente foi preservado, não recriado. Para um container descartável, inspecione antes de remover; para preservar o banco, conecte-o à rede adicional.

```bash
docker network create backend-net
docker network create db-net
docker ps -a --filter "name=^/app$"
docker run -d --name app --network backend-net mynode_app_network
docker logs app
docker inspect --format='{{json .NetworkSettings.Networks}}' db
docker network connect db-net db
docker network connect db-net app
docker start app
docker logs --since 30s app
```

O erro real `MongooseServerSelectionError: getaddrinfo ENOTFOUND db` indicava falha de resolução de nome, anterior à conexão TCP. Conectar apenas db à db-net não resolveu; app também precisava participar. Após conectar app e iniciá-lo, o log confirmou `Connected to MongoDB`.

| Rede | app | db |
|---|---|---|
| backend-net | 172.19.0.2 | — |
| db-net | 172.20.0.3 | 172.20.0.2 |
| my-network | — | 172.18.0.2 |

```mermaid
flowchart LR
  A[app Node.js] --- B[backend-net 172.19.0.2]
  A ---|172.20.0.3| N[db-net]
  N ---|172.20.0.2| D[db MongoDB]
  D --- M[my-network 172.18.0.2]
```

A rede compartilhada é db-net. O banco ainda participa de my-network; portanto não está exclusivamente isolado. Não fixe os IPs no código, pois podem mudar. A aplicação com duas interfaces não vira automaticamente um roteador entre redes.

```bash
# Inspect network names and addresses.
docker inspect --format='{{range $name, $net := .NetworkSettings.Networks}}{{$name}}: {{$net.IPAddress}}{{println}}{{end}}' app
docker inspect --format='{{range $name, $net := .NetworkSettings.Networks}}{{$name}}: {{$net.IPAddress}}{{println}}{{end}}' db
```

Go Templates: range percorre a coleção; $name é a chave, $net é o objeto; IPAddress é o campo; println quebra a linha. Analogia JavaScript:

```javascript
Object.entries(container.NetworkSettings.Networks)
  .forEach(([name, network]) => {
    console.log(`${name}: ${network.IPAddress}`);
  });
```

### Aula 05 — Network do tipo Host

```bash
docker run -d --name nginx --network host nginx
docker ps
curl localhost
```

Resultado real: HTML `Welcome to nginx!`. A coluna PORTS ficou vazia: não há publicação explícita, mas o serviço escuta na porta 80. Já `80/tcp` e `27017/tcp` em outros containers não indicam publicação no host. O teste funcionou no Windows; a configuração do Desktop não foi inspecionada.

```mermaid
flowchart LR
  H[Host localhost:8080] --> P[Port mapping 8080:80] --> B[Nginx bridge :80]
  H2[Host localhost:80] --> N[Nginx host :80]
```

Comparação complementar: `docker run -d --name nginx-bridge -p 8080:80 nginx` e `curl localhost:8080`. No Linux nativo host compartilha namespace de rede; no Desktop o suporte opera na camada 4, TCP/UDP, não equivale a compartilhar todas as interfaces físicas. Conflitos de portas são possíveis nos dois modos; host reduz isolamento. Prefira bridge salvo necessidade demonstrada.

### Aula 06 — Entendendo o host.docker.internal

O laboratório usou web.js, não app_host.js. Primeiro `node web.js` falhou com MODULE_NOT_FOUND. `ls -la` confirmou ausência do arquivo. Depois a imagem mostrou falha no require de Express; instalação sugerida, mas não confirmada.

```bash
ls -la
find "$(git rev-parse --show-toplevel)" -name "web.js"
touch web.js
code web.js
npm install express
node web.js
# In a second terminal:
curl http://localhost:3000
```

Código apresentado na aula (web.js):

```javascript
const express = require("express");
const app = express();

// Define the root HTTP endpoint.
app.get("/", (req, res) => {
  res.send("Hello World");
});

// Listen on all IPv4 interfaces.
app.listen(3000, "0.0.0.0", () => {
  console.log("Example app listening on port 3000");
});
```

127.0.0.1 é loopback; localhost normalmente resolve para loopback; 0.0.0.0 é endereço de escuta em todas as interfaces IPv4, não um destino recomendado para clientes. Firewall e binding determinam alcance. Não exponha serviços sensíveis desnecessariamente.

```bash
docker network ls
docker network inspect bridge
docker network inspect bridge | grep Gateway
docker run -d --add-host=host.docker.internal:host-gateway --name nginx nginx
docker ps
```

Resultados reais: bridge subnet 172.17.0.0/16, gateway 172.17.0.1, docker0, MTU 1500, IPv4 habilitado, IPv6 desabilitado, IP masquerade e ICC habilitados, Internal false. IPAM default; scope local. Containers observados: compassionate_fermi 172.17.0.2 (MongoDB), objective_merkle 172.17.0.3 (Nginx), affectionate_colden 172.17.0.4. O último comando criou nginx com sucesso, PORTS 80/tcp. A comunicação HTTP não foi testada no registro.

```mermaid
flowchart TD
  W[Windows host Express :3000]
  subgraph L[Docker Desktop Linux backend]
    G[bridge gateway 172.17.0.1]
    C[Container HTTP client]
    C --- G
  end
  C -->|host.docker.internal:3000| W
```

No Docker Desktop, host.docker.internal é disponibilizado automaticamente. gateway.docker.internal identifica o gateway da VM. O gateway da bridge Linux não é necessariamente o endereço do Windows. --add-host escreve /etc/hosts; host-gateway é substituído pelo endereço configurado pelo daemon (por padrão gateway da bridge padrão no Engine). No Desktop a entrada explícita pode substituir a resolução automática; inspecione antes de concluir que ambos são equivalentes.

```bash
# Inspect the explicit mapping (suggested, not confirmed).
docker exec nginx cat /etc/hosts
docker exec nginx cat /etc/hosts | grep host.docker.internal
# Test Desktop automatic resolution with a disposable HTTP client.
docker run --rm curlimages/curl http://host.docker.internal:3000
# Linux native: add the mapping explicitly.
docker run --rm --add-host=host.docker.internal:host-gateway curlimages/curl http://host.docker.internal:3000
```

Esses testes pressupõem servidor ativo e acessível. No Linux nativo, o serviço precisa escutar em interface alcançável pela bridge; firewall pode bloquear. Não foram executados no registro.

## Parte III — Referência rápida e boas práticas

| Comando | Finalidade |
|---|---|
| docker network ls | Listar redes |
| docker network create NAME | Criar bridge personalizada |
| docker network inspect NAME | Ver IPAM, opções e endpoints |
| docker network connect NET CONTAINER | Adicionar conexão |
| docker network disconnect NET CONTAINER | Remover conexão (não testado) |
| docker network rm NAME | Remover rede sem endpoints ativos |
| docker network prune | Remover redes não utilizadas; revisar antes |
| docker logs app | Histórico disponível |
| docker logs --tail 10 app | Últimas dez linhas |
| docker logs --since 30s app | Últimos 30 segundos |
| docker logs -f app | Acompanhar logs |
| docker logs -t app | Incluir timestamps |

### Git Bash, Linux e PowerShell

Comandos Docker simples são iguais nos três ambientes. Para filtragem:

```bash
# Git Bash / Linux
docker network inspect bridge | grep Gateway
docker exec nginx cat /etc/hosts | grep host.docker.internal
# Portable Go template
docker network inspect bridge --format='{{range .IPAM.Config}}{{.Gateway}}{{println}}{{end}}'
```

```powershell
# PowerShell
docker network inspect bridge | Select-String "Gateway"
docker exec nginx cat /etc/hosts | Select-String "host.docker.internal"
Get-ChildItem -Force
New-Item web.js -ItemType File
curl.exe http://localhost:3000
```

No Git Bash, `ls -la`, `touch web.js` e `curl http://localhost:3000` são adequados. Se MSYS converter caminhos Linux passados ao Docker, use `MSYS_NO_PATHCONV=1 docker exec nginx cat /etc/hosts`. No PowerShell, curl pode ser alias em versões antigas; curl.exe evita ambiguidade.

### Diagnóstico e segurança

| Sintoma | Diagnóstico / ação |
|---|---|
| network not found | Conferir nome com network ls; limpar Created descartável |
| Conflict name | Inspecionar ps -a; reutilizar ou remover com cuidado |
| MongoParseError | Remover opção obsoleta do Mongoose |
| ENOTFOUND db | Conferir redes compartilhadas e DNS |
| MODULE_NOT_FOUND web.js | Conferir diretório e criar/salvar arquivo |
| MODULE_NOT_FOUND express | Verificar npm ls express; instalar se ausente |
| Connection refused | Conferir processo, porta e binding |
| Timeout | Investigar rotas, firewall e disponibilidade |

Logs antigos permanecem após docker start. Up não prova prontidão. Use logs recentes e testes de aplicação. Não publique o banco sem necessidade; use autenticação, TLS, secrets, backups e menor privilégio. Redes não são autorização de aplicação. Não use mongo:latest ou node:lts-alpine como versões imutáveis em produção; fixe versões/digests conforme política. Os exemplos sem autenticação são apenas laboratório.

### Aplicações profissionais e leitura complementar

Frontend: o navegador do usuário não resolve db ou nomes internos Docker; um servidor Next.js dentro da rede pode resolver o backend, mas o navegador precisa de URL acessível. Backend Go: use DNS de serviço, timeouts e configuração por ambiente. E-commerce: API de pedidos em duas redes, banco somente na rede de dados. IA: agente Python em container pode consultar Ollama no host via http://host.docker.internal:11434/api/tags se estiver acessível; não foi testado.

Livro Full Cycle, Wesley Willians, edição 20/03/2024: Introdução à Arquitetura de Software, páginas impressas 42 (confiabilidade, segurança e redes separadas para backup) e 58–59 (segurança ponta a ponta e padrões abertos). A leitura conecta segmentação ao projeto de segurança; não é um tutorial de Docker. Como separar API, banco e backup sem depender apenas da rede? Como aplicar autenticação entre serviços Go e agentes de IA? Leituras ainda não confirmadas.

### Exercícios propostos — não realizados

1. Criar duas redes e demonstrar falha DNS entre serviços separados; conectar app à rede do banco e validar logs recentes.
2. Inspecionar IPs e explicar por que nomes são preferíveis a IPs fixos.
3. Em laboratório descartável, desconectar app da rede de dados e testar uma nova conexão; restaurar a rede.
4. Comparar Nginx bridge com porta publicada e host networking; explicar a coluna PORTS.
5. Iniciar Express no host e testar host.docker.internal com cliente descartável; comparar resolução automática e explícita sem presumir equivalência.
6. Desenhar arquitetura frontend, API Go e banco; indicar quais serviços precisam de acesso externo.

### Registro de progresso

| Aula | Duração | Situação |
|---|---|---|
| 01 Introdução a Network | 03:48 | Assistida |
| 02 Rede bridge na prática | 05:11 | Assistida |
| 03 Conectando no MongoDB através de nossa aplicação | 11:21 | Assistida; conexão validada |
| 04 Containers em múltiplas networks | 08:10 | Assistida; conexão validada |
| 05 Network do tipo Host | 08:35 | Assistida; HTTP validado |
| 06 Entendendo o host.docker.internal | 16:26 | Assistida; validação parcial |
| 07 Resumo do capítulo | — | Concluído |

Total 53min31s, 7/7 conteúdos. Objetivos individuais: nenhum confirmado. Avaliação teórica e consolidação pendentes. Express, /etc/hosts, HTTP container→host e desconexão ainda não validados. Acumulado registrado: 56 conteúdos, 8h00min27s, 59/69 questões (85,51%) de módulos anteriores.

### Referências técnicas para consulta

- Resumo oficial Full Cycle 4.0, módulo 02.01.07, fornecido pelo aluno.
- https://docs.docker.com/engine/network/drivers/bridge/
- https://docs.docker.com/engine/network/drivers/host/
- https://docs.docker.com/desktop/features/networking/
- https://docs.docker.com/reference/cli/docker/container/run/
- https://docs.docker.com/reference/cli/docker/network/connect/
- https://docs.docker.com/reference/cli/docker/network/inspect/
- https://mongoosejs.com/docs/migrating_to_6.html
- https://expressjs.com/en/starter/hello-world.html

Referências externas indicadas para consulta, não verificadas online nesta elaboração.
