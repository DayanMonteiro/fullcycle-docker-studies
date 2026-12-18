# 05 — VS Code e Dev Containers

**Full Cycle 4.0 · Docker para Desenvolvimento · Módulo 02.02.07**

Guia de consulta sobre ambientes de desenvolvimento reproduzíveis, integração com IDEs e desenvolvimento remoto. A sequência segue as 14 aulas da grade curricular; os exemplos consolidam os laboratórios e incluem ajustes complementares de boas práticas.

## 1. Introdução ao Dev Container

Dev Containers é uma especificação para descrever um ambiente de desenvolvimento em containers. A extensão **Dev Containers** do VS Code (`ms-vscode-remote.remote-containers`) utiliza essa configuração para preparar o ambiente e conectar a IDE a ele.

O objetivo é versionar ferramentas, runtimes, extensões e configurações do projeto, reduzindo diferenças entre máquinas e o tempo de onboarding. O Dockerfile define a imagem; o Compose organiza serviços; o `devcontainer.json` configura a experiência de desenvolvimento.

```mermaid
flowchart LR
    A["VS Code no host"] --> B["Dev Containers"]
    B --> C["Docker Engine"]
    C --> D["Container de desenvolvimento"]
    D --> E["Runtime e ferramentas"]
    F["Código no host"] <-->|Bind mount| D
```

Pré-requisitos: Docker funcionando, VS Code e extensão Dev Containers. No Windows, o WSL 2 é uma opção recomendada; em Linux, pode-se usar Docker Engine diretamente.

```bash
docker version
docker compose version
docker context show
```

Na paleta de comandos do VS Code, use **Dev Containers: Add Dev Container Configuration Files...** para configurar; **Reopen in Container** para abrir; **Rebuild Container** quando modificar a imagem ou as Features; **Show Container Log** para diagnosticar falhas.

## 2. Imagens predefinidas

Uma imagem pronta permite começar sem escrever um Dockerfile. Exemplo de ambiente Java com uma imagem de terceiros baseada no Eclipse Temurin:

**.devcontainer/devcontainer.json**

```json
{
  "name": "Java (Temurin)",
  "image": "ghcr.io/bare-devcontainer/temurin:25-trixie",
  "remoteUser": "dev",
  "init": true,
  "runArgs": ["--cap-drop=ALL"],
  "securityOpt": ["no-new-privileges"],
  "mounts": [
    {
      "source": "${devcontainerId}-maven",
      "target": "/home/dev/.m2",
      "type": "volume"
    }
  ],
  "customizations": {
    "vscode": {
      "extensions": ["vscjava.vscode-java-pack"],
      "settings": {
        "java.jdt.ls.java.home": "/usr/lib/jvm/temurin",
        "[java]": {
          "editor.defaultFormatter": "redhat.java",
          "editor.formatOnSave": true
        }
      }
    }
  }
}
```

O volume preserva o cache Maven durante recriações. Pode-se aplicar a mesma estratégia a Gradle e histórico do shell. A imagem deve ser de origem confiável; fixe versões ou digests conforme a necessidade de reprodução e atualize-os deliberadamente. As restrições de capacidades e privilégios acima dependem da compatibilidade com as tarefas do projeto.

**Validação dentro do container:**

```bash
java --version
javac --version
whoami
cat /etc/os-release
pwd
```

O código da aplicação fica no workspace (por exemplo, `src/`), não dentro de `.devcontainer/`. Para um arquivo Java simples na raiz, execute `javac Main.java && java Main`; ignore artefatos `*.class` no Git.

Se a lista de templates da extensão não aparecer, verifique a extensão, conectividade e logs; ainda é possível criar o JSON manualmente.

## 3. Dockerfile próprio

Quando o ambiente precisa de dependências específicas, utilize um Dockerfile de desenvolvimento. O exemplo mantém o usuário não root e prepara a pasta de trabalho antes de trocar o usuário.

**Dockerfile.dev**

```dockerfile
FROM node:22.8.0-slim
ARG NODEMON_VERSION=3.1.7

RUN apt-get update && \
    apt-get install -y --no-install-recommends curl && \
    npm install -g nodemon@${NODEMON_VERSION} && \
    rm -rf /var/lib/apt/lists/*

COPY --chmod=755 start.sh /start.sh
RUN mkdir -p /home/node/app/node_modules && \
    chown -R node:node /home/node/app

USER node
WORKDIR /home/node/app
EXPOSE 3000
CMD ["/start.sh"]
```

**start.sh** (salvar com LF)

```bash
#!/bin/bash
set -e
npm install
exec tail -f /dev/null
```

O script instala dependências no início e mantém o ambiente disponível para iniciar a aplicação manualmente ou pelo debugger. O `set -e` impede que uma falha no npm fique mascarada pelo comando seguinte. Em um projeto com lockfile consistente, `npm ci` pode substituir `npm install` para instalações reproduzíveis.

**.devcontainer/devcontainer.json**

```json
{
  "name": "Node Development",
  "build": {
    "context": "..",
    "dockerfile": "../Dockerfile.dev"
  },
  "overrideCommand": false,
  "remoteUser": "node",
  "workspaceFolder": "/home/node/app",
  "workspaceMount": "source=${localWorkspaceFolder},target=/home/node/app,type=bind",
  "mounts": [
    "source=${devcontainerId}-node-modules,target=/home/node/app/node_modules,type=volume"
  ]
}
```

O bind mount disponibiliza o código do host; o volume separado evita misturar dependências do host com as instaladas no ambiente Linux. A permissão do volume precisa permitir escrita pelo usuário `node`; a criação do diretório na imagem ajuda volumes novos, mas não corrige volumes antigos ou permissões do bind mount. `overrideCommand: false` preserva o CMD da imagem.

```bash
# On the host
docker build -f Dockerfile.dev -t node-dev .
# Inside the dev container
whoami
node --version
npm --version
nodemon --version
npm list --depth=0
```

As versões da imagem e do nodemon são as do exercício, não sugestões de versões mais recentes. Use versões suportadas nos projetos novos.

## 4. Docker Compose próprio

Compose é apropriado quando a aplicação depende de banco, cache, broker ou outras APIs. A IDE conecta-se a um serviço; os demais executam como dependências independentes.

Estrutura de exemplo:

```text
project/
  .devcontainer/
    devcontainer.json
  Dockerfile.dev
  start.sh
  compose.yaml
  package.json
  src/
    index.js
```

**compose.yaml**

```yaml
services:
  web1:
    build:
      context: .
      dockerfile: Dockerfile.dev
    volumes:
      - .:/home/node/app
      - node_modules:/home/node/app/node_modules
    environment:
      DB_HOST: db
    depends_on:
      db:
        condition: service_healthy
  db:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: ${MYSQL_ROOT_PASSWORD:?Set a local password}
      MYSQL_DATABASE: app
    volumes:
      - db_data:/var/lib/mysql
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "127.0.0.1"]
      interval: 5s
      timeout: 5s
      retries: 12
volumes:
  node_modules:
  db_data:
```

Defina a variável de senha em um `.env` ignorado pelo Git. Em aplicações reais prefira usuário dedicado de banco. O healthcheck acima verifica disponibilidade do servidor, não valida autenticação nem o schema.

**.devcontainer/devcontainer.json**

```json
{
  "name": "Web and Database",
  "dockerComposeFile": "../compose.yaml",
  "service": "web1",
  "runServices": ["web1", "db"],
  "workspaceFolder": "/home/node/app",
  "remoteUser": "node",
  "shutdownAction": "stopCompose",
  "forwardPorts": [3000]
}
```

`service` seleciona onde trabalham terminal, extensões remotas e debugger; `runServices` seleciona os serviços a iniciar (dependências também podem ser iniciadas). `shutdownAction` determina o comportamento ao encerrar a sessão. A aplicação acessa o banco por `db:3306`, não por `localhost`.

```mermaid
flowchart LR
    A["VS Code"] --> B["web1 - Node"]
    B -->|db:3306| C["db - MySQL"]
    B --> D["Volume node_modules"]
    C --> E["Volume db_data"]
```

```bash
docker compose config -q
docker compose up -d --build
docker compose ps
docker compose logs web1
docker compose exec web1 bash
```

Antes de abrir pela extensão, valide o Compose. Se a IDE estiver gerenciando os serviços, evite subir um segundo projeto com as mesmas portas.

## 5. Arquitetura do Dev Container

O VS Code local apresenta a interface. O VS Code Server no ambiente remoto executa tarefas, terminal e extensões que precisam acessar o código e as ferramentas. Extensões de interface podem permanecer locais.

```mermaid
flowchart LR
    A["Interface VS Code"] <-->|Conexão remota| B["VS Code Server"]
    B --> C["Terminal e debugger"]
    B --> D["Extensões remotas"]
    C --> E["Runtime da aplicação"]
    F["Workspace"] <--> B
```

O terminal integrado passa a usar o sistema de arquivos e os executáveis do container. Logo, `docker ps` pode retornar `command not found` dentro dele ainda que Docker esteja rodando no host. Isso não significa falha no Dev Container.

**Complemento de segurança:** só instale Docker CLI no ambiente se o projeto precisar. Docker-outside-of-Docker usa o daemon de fora, normalmente via socket; essa autorização pode conceder amplo controle sobre o host. Docker-in-Docker utiliza outro daemon e possui custos e requisitos de segurança próprios. Nenhuma das opções é necessária para editar ou executar uma aplicação Node ou Java.

## 6. Nome do projeto

- `name` no devcontainer.json: identificação amigável da configuração na IDE.
- `name` no Compose, `COMPOSE_PROJECT_NAME` ou `docker compose -p`: identidade do projeto Compose e prefixo de muitos recursos.
- `service`: nome lógico do serviço e nome DNS na rede Compose.
- Nome do container: identificação da instância; não é obrigatório personalizá-lo.

```bash
docker compose -p feature-demo up -d
docker compose -p feature-demo ps
docker compose ls
```

Projetos distintos podem coexistir, mas não publicar a mesma porta do host simultaneamente. Volumes e redes explicitamente externos ou com nome fixo podem ser compartilhados independentemente do prefixo.

## 7. Extensões do VS Code

Declare as extensões relevantes ao projeto em vez de depender da instalação manual de cada desenvolvedor.

```json
{
  "customizations": {
    "vscode": {
      "extensions": [
        "dbaeumer.vscode-eslint",
        "esbenp.prettier-vscode",
        "firsttris.vscode-jest-runner"
      ],
      "settings": {
        "editor.formatOnSave": true,
        "editor.defaultFormatter": "esbenp.prettier-vscode"
      }
    }
  }
}
```

Essas extensões são exemplos para JavaScript/TypeScript. A instalação de uma extensão não instala necessariamente as ferramentas CLI nem as dependências do projeto. As configurações do formatter e do lint também devem ser consistentes com os arquivos versionados.

## 8. Features

Features são componentes reutilizáveis publicados para Dev Containers. Instalam ferramentas e podem adicionar configurações ao ambiente durante sua preparação, evitando repetir instruções em Dockerfiles.

```json
{
  "features": {
    "ghcr.io/devcontainers/features/common-utils:2": {
      "username": "node",
      "installZsh": true,
      "installOhMyZsh": true,
      "configureZshAsDefaultShell": true
    },
    "ghcr.io/devcontainers/features/git:1": {},
    "ghcr.io/devcontainers/features/github-cli:1": {}
  }
}
```

O laboratório também explorou Features comunitárias para histórico do shell e plugins Zsh: `ghcr.io/stuartleeks/dev-container-features/shell-history:0` e `ghcr.io/devcontainers-extra/features/zsh-plugins:0`. Consulte as opções e requisitos publicados antes de adicionar; tags de versão major não congelam todas as atualizações.

```bash
git --version
gh --version
zsh --version
echo "$SHELL"
```

**Diagnóstico prático:** uma Feature comunitária de configuração apresentou `env: node: No such file or directory` numa imagem Java. O log também indicava uma dependência opcional de Node descartada. A causa imediata era a ausência do executável; remover a Feature desnecessária permitiu iniciar o ambiente. Se ela for realmente necessária, confirme as dependências declaradas, instale o runtime apropriado e verifique a ordem de instalação. Não adicione Node a todos os ambientes indiscriminadamente.

Features e templates podem executar scripts durante o build. Revise origem, permissões e código; prefira fontes confiáveis. Após modificar Features, reconstrua o Dev Container.

## 9. Assinatura de commits

A assinatura criptográfica comprova que o commit foi assinado por uma chave associada ao autor, segundo as regras de verificação da plataforma. Não é o mesmo que autenticação para clone/push.

```bash
git config --get user.name
git config --get user.email
git config --get gpg.format
git config --get user.signingkey
git config --get commit.gpgsign
git commit -S -m "docs: update environment guide"
git log -1 --show-signature
```

O comando de commit pressupõe arquivos já staged e uma chave configurada. Para assinar todos os commits do repositório, use `git config commit.gpgsign true`. GitHub aceita assinatura SSH, GPG ou S/MIME; configure a chave de assinatura e registre a chave pública conforme a documentação.

Dev Containers pode reutilizar credenciais Git e encaminhar agentes conforme o ambiente. Valide a disponibilidade do agente e da chave antes de assinar; o acesso para push não garante que a assinatura funcione. Nunca copie chaves privadas ou tokens para a imagem, Dockerfile ou repositório. Em Codespaces, examine a configuração de assinatura gerenciada pelo GitHub.

## 10. Novas janelas e containers do serviço atual

- **Reopen in Container**: abre o workspace usando sua configuração.
- **Attach to Running Container...**: conecta uma janela a um container já executando; não equivale a recriar toda a configuração.
- **Open Folder in Container...**: abre outro workspace/configuração.
- Para trabalhar em outro serviço Compose, crie outra configuração apontando para esse serviço e abra uma nova janela.

Uma janela adicional pode conectar-se ao mesmo container em vez de criar outro. Se duas janelas compartilham a stack, considere `shutdownAction: "none"` e encerre os serviços explicitamente quando terminar. Observe os nomes e estados dos containers pelo host.

## 11. Múltiplos ambientes e profiles

Separe configurações quando os contextos de desenvolvimento forem diferentes. Exemplo de estrutura:

```text
project/
  compose.yaml
  .devcontainer/
    web/
      devcontainer.json
      compose.override.yaml
    worker/
      devcontainer.json
```

**.devcontainer/web/devcontainer.json**

```json
{
  "name": "Web Development",
  "dockerComposeFile": [
    "../../compose.yaml",
    "compose.override.yaml"
  ],
  "service": "web1",
  "workspaceFolder": "/home/node/app",
  "shutdownAction": "none"
}
```

**.devcontainer/web/compose.override.yaml**

```yaml
services:
  web1:
    environment:
      NODE_ENV: development
```

Os caminhos da lista `dockerComposeFile` são relativos ao devcontainer.json. Para a configuração Compose resultante, os caminhos relativos dos arquivos combinados são interpretados em relação ao primeiro arquivo Compose (salvo opções específicas de diretório de projeto). Confira a estrutura real, não copie cegamente caminhos com `../`.

Profiles permitem ativar serviços opcionais, por exemplo uma interface de administração do banco:

```yaml
services:
  phpmyadmin:
    image: phpmyadmin:5.2
    profiles: [debug]
    environment:
      PMA_HOST: db
    ports:
      - "127.0.0.1:8080:80"
```

O trecho deve ser incorporado ao Compose que já define `db`. Serviços opcionais não iniciam automaticamente sem ativar o profile, salvo quando explicitamente selecionados e suas dependências.

```bash
docker compose --profile debug up -d
docker compose --profile debug ps
docker compose -f compose.yaml \
  -f .devcontainer/web/compose.override.yaml config -q
docker compose --profile "*" config -q
```

Para a IDE, escolha serviços necessários em `runServices` ou configure profiles no ambiente que invoca o Compose; valide os serviços efetivamente iniciados. Não use profiles para proteger credenciais.

## 12. Forward ports

Port forwarding do VS Code encaminha uma porta remota para uma porta local através da conexão da IDE. Diferentemente de `ports` do Compose, não exige publicar a porta no Docker Engine para aquele acesso.

```json
{
  "forwardPorts": [3000, "db:3306"],
  "portsAttributes": {
    "3000": {
      "label": "Web application",
      "onAutoForward": "notify"
    }
  }
}
```

```mermaid
flowchart LR
    A["Browser local"] -->|localhost:3000| B["Túnel VS Code"]
    B --> C["web1:3000"]
    C -->|Rede Compose| D["db:3306"]
```

O exemplo pressupõe que o serviço `db` esteja acessível na mesma rede; encaminhe a porta do banco só quando necessário. A aba **Ports** mostra a porta local efetiva, que pode mudar se outra aplicação usar a porta desejada.

`EXPOSE` documenta a porta da imagem; `ports: ["127.0.0.1:3000:3000"]` publica no host local; `forwardPorts` configura o túnel da IDE. Para publicação pelo Docker, a aplicação normalmente precisa ouvir em `0.0.0.0` dentro do container. Não exponha bancos ou portas de debug à rede pública.

## 13. Debug

Com a IDE conectada, o debugger pode iniciar o Node dentro do próprio container, sem mapear publicamente a porta do inspector.

**.vscode/launch.json**

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Node API",
      "type": "node",
      "request": "launch",
      "program": "${workspaceFolder}/src/index.js",
      "cwd": "${workspaceFolder}",
      "console": "integratedTerminal",
      "skipFiles": ["<node_internals>/**"]
    }
  ]
}
```

Coloque um breakpoint dentro de uma rota; inicie com F5 e faça uma requisição. Inspecione variáveis, call stack e avance passo a passo. Verifique que outro processo não esteja usando a porta da aplicação.

Para attach a processo existente dentro do mesmo container, inicie `node --inspect=127.0.0.1:9229 src/index.js` e configure o debugger Node com `request: "attach"` e `port: 9229`. Para TypeScript, configure source maps quando exigido pelo build. Não publique o inspector: ele permite controlar o processo.

## 14. GitHub Codespaces

Codespaces provisiona um ambiente remoto de desenvolvimento em infraestrutura gerenciada pelo GitHub. A configuração Dev Container versionada pode orientar a criação desse ambiente, o que aproxima a experiência local da remota.

```mermaid
flowchart LR
    A["Repositório GitHub"] --> B["Configuração Dev Container"]
    B --> C["Codespace remoto"]
    C <-->|Conexão| D["VS Code ou navegador"]
    C --> E["Commit e push"]
```

Fluxo: abrir o repositório, selecionar **Code > Codespaces**, criar o ambiente, aguardar o provisionamento, validar ferramentas e executar a aplicação. O mesmo JSON pode exigir adaptações por limitações de plataforma, caminhos e recursos.

Confira o consumo e os limites do plano. Fechar a aba não garante que o Codespace parou; parar interrompe a computação, mas mantém armazenamento, enquanto excluir remove o ambiente. Salve e envie alterações importantes ao repositório antes da exclusão. Use secrets do Codespaces, nunca credenciais no Dockerfile.

## 15. Troubleshooting de consulta rápida

**Container encerra com código 127 e `/start.sh: not found`**, embora o arquivo exista: verifique o interpretador e o final de linha. CRLF na primeira linha pode fazer Linux procurar `/bin/bash\r`, que não existe.

```bash
# From a shell supporting these commands
cat -A start.sh
sed -i 's/\r$//' start.sh
git ls-files --eol -- '*.sh'
```

Prevenção no repositório, por meio de **.gitattributes**:

```gitattributes
*.sh text eol=lf
```

```bash
git add .gitattributes
git add --renormalize .
git diff --cached --stat
git ls-files --eol -- '*.sh'
```

A renormalização atualiza o índice, não necessariamente os arquivos da árvore de trabalho. Corrija scripts que ainda indiquem `w/crlf` com o editor em LF ou `sed`, e revise o diff. Depois reconstrua a imagem. O erro com CRLF foi reproduzido e resolvido no laboratório.

**Outros sintomas e diagnósticos**

- `EACCES` em node_modules: confira `id`, `ls -ld node_modules` e propriedade do volume; prepare o diretório antes de USER ou corrija o volume específico. Não use chmod 777 como solução genérica.
- `Cannot find module`: confirme workspace, `package.json`, existência do módulo e instalação no volume correto (`npm list --depth=0`).
- `docker: command not found`: execute o comando no host, a menos que Docker de dentro do container seja requisito real.
- `compose file ... not found`: confira o caminho a partir do JSON, a grafia e o diretório de trabalho; execute `find . -name 'compose*.yaml'` ou procure o nome efetivo.
- `port is already allocated`: use `docker ps --filter publish=3000` para localizar quem publicou a porta; pare somente o serviço conflitante ou use outra porta.
- `env: node: No such file or directory` na instalação de Feature: consulte logs e dependências; remova componentes opcionais incompatíveis.
- Banco não resolve por nome: confirme que os serviços compartilham a rede Compose e use o DNS do serviço; conexões recusadas também exigem conferir porta e disponibilidade.
- Mudança no Dockerfile ou Features não aparece: reconstrua o ambiente; alterações na aplicação montada normalmente não exigem rebuild.

## 16. Boas práticas e validação final

- Versione Dockerfile, Compose, devcontainer.json, configurações compartilháveis da IDE e lockfiles.
- Use usuário não root, limite privilégios e instale apenas ferramentas necessárias.
- Ignore `.env`, chaves privadas, dependências e arquivos de build; ofereça `.env.example` sem segredos.
- Diferencie ambiente de desenvolvimento da imagem de produção: ferramentas de debug e editor não precisam ir para produção.
- Valide um clone limpo: abrir no container, instalar dependências, rodar testes, iniciar aplicação, depurar uma rota e confirmar que alterações se mantêm no Git.
- Não execute `docker compose down -v` sem avaliar a perda dos dados persistidos.

**Exercício de consolidação (complementar):** crie um Dev Container para uma API TypeScript com banco separado. Inclua formatter, um runtime fixado, volume de dependências e encaminhamento local da porta. Verifique o funcionamento em outro host ou clone limpo. Como extensão, repita a arquitetura com Go ou Python; para IA, use um índice vetorial como serviço opcional e injete a chave da API por secret de desenvolvimento.

**Perguntas para revisão**

1. Por que a IDE pode funcionar dentro do container sem o Docker CLI?
2. Como diferenciar `workspaceFolder` de `workspaceMount`?
3. Qual a vantagem de um volume separado para node_modules?
4. Quando escolher Dockerfile em vez de uma Feature?
5. O que muda entre `service`, `runServices` e profiles?
6. Por que encaminhar uma porta é diferente de publicá-la?
7. Por que o CRLF pode causar exit 127 mesmo com um script presente?
8. Como evitar que uma chave de API seja incorporada à imagem?

## 17. Leitura complementar e referências

**Livro Full Cycle (Wesley Willians):** Introdução à Arquitetura de Software, seção “Fácil instalação”, páginas impressas 48–49; e capítulo “Características”, seção “Automação de infraestrutura”, página 255. A primeira leitura relaciona padronização e configuração ao onboarding; a segunda conecta automação de ambientes a testes e CI/CD. São referências conceituais, não um tutorial de Dev Containers. Nota técnica: containers Linux compartilham o kernel do host Linux (ou da VM Linux); imagens fornecem principalmente o espaço de usuário, não um kernel próprio.

**Documentação oficial e links de apoio:**

- [Development Containers Specification](https://containers.dev/)
- [Dev Container Features](https://containers.dev/features)
- [VS Code — Developing inside a Container](https://code.visualstudio.com/docs/devcontainers/containers)
- [VS Code — Create a Dev Container](https://code.visualstudio.com/docs/devcontainers/create-dev-container)
- [VS Code — Sharing Git credentials](https://code.visualstudio.com/remote/advancedcontainers/sharing-git-credentials)
- [GitHub — Signing commits](https://docs.github.com/en/authentication/managing-commit-signature-verification/signing-commits)
- [Docker — Compose environment variables](https://docs.docker.com/compose/how-tos/environment-variables/envvars/)
- [GitHub Codespaces](https://github.com/codespaces)
- [GitHub — Understanding the codespace lifecycle](https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle)

Os exemplos de configuração são didáticos e independentes de caminhos de máquinas. Os comandos de validação são reproduzíveis; nem todos os exemplos complementares foram executados no laboratório.
