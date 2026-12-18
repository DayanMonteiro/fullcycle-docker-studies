# 02 - Container Runtimes

**Full Cycle 4.0 · Containers Deep Dive**

Guia de consulta sobre runtimes, LXC/LXD, Docker, rkt, CRI-O e Podman, com a prática do módulo e comparação técnica. Explicações complementares foram revisadas na documentação oficial.

## 1. O que é um runtime?

Um container runtime é um componente que participa da criação e execução de containers. Dependendo do nível, ele pode gerenciar imagens, ciclo de vida ou configurar o processo isolado. Rede, armazenamento e logs podem ser responsabilidade de outros componentes ou integrações.

```mermaid
flowchart LR
    A["Solicitação do usuário"] --> B["Ferramenta / engine"]
    B --> C["Runtime"]
    C --> D["Processo isolado"]
    D --> E["Kernel Linux"]
```

**OCI** (Open Container Initiative) define padrões, incluindo especificações para imagens e execução. **CRI** (Container Runtime Interface) é a interface entre Kubernetes e runtimes compatíveis. OCI e CRI não são a mesma interface.

## 2. LXC e LXD

**LXC** (Linux Containers) fornece ferramentas e bibliotecas para containers Linux utilizando recursos do kernel, como namespaces e cgroups. É frequentemente usado para containers de sistema, que podem executar múltiplos processos e serviços.

**LXD** é um gerenciador que oferece API, imagens, redes, armazenamento, perfis e gerenciamento de instâncias. Além de containers, pode gerenciar máquinas virtuais quando suportadas. O cliente de linha de comando do LXD chama-se `lxc`; ele envia solicitações ao serviço LXD. O nome não deve ser confundido automaticamente com as ferramentas de linha de comando de baixo nível do projeto LXC.

```mermaid
flowchart LR
    A["lxc CLI"] --> B["Serviço LXD"]
    B --> C["Container de sistema"]
    C --> D["init e serviços"]
```

A aula compara LXC com Docker: o primeiro costuma representar um ambiente Linux mais completo; Docker é frequentemente utilizado para serviços ou aplicações. São usos comuns, não limitações absolutas. Antes do LXC já existiam outras tecnologias de isolamento; ele não foi o primeiro sistema de containers.

## 3. Prática: instalação e inicialização do LXD

Exemplo em Ubuntu com Snap. Confira os requisitos do ambiente; em Windows, os comandos Linux devem ser executados no Ubuntu/WSL, não no Git Bash.

```bash
sudo apt update
sudo apt install snapd
sudo snap install lxd
```

`apt update` atualiza a lista de pacotes; não instala atualizações gerais. `snapd` gerencia pacotes Snap. O canal e a versão instalada podem variar; instalar via Snap não implica usar necessariamente a versão mais recente disponível em todos os canais.

O grupo `lxd` dá acesso privilegiado ao serviço; conceda-o apenas a usuários confiáveis. Antes de mudar o grupo, confira:

```bash
getent group lxd
id -nG
```

Se o usuário já estiver cadastrado, mas a sessão ainda não mostrar `lxd`, um novo login ou `newgrp lxd` pode atualizar o contexto do shell. Se o comando `newgrp` estiver ausente, no Ubuntu usado no laboratório o pacote `util-linux-extra` o fornece. Adicione o usuário ao grupo apenas quando necessário e com conhecimento do impacto.

```bash
newgrp lxd
id -nG
lxd init --auto
uname -m
```

`lxd init --auto` escolhe padrões para iniciar o serviço; não garante que toda configuração seja adequada para produção. `uname -m` mostra a arquitetura do ambiente: `x86_64` corresponde à família AMD64, enquanto `aarch64` corresponde a ARM64.

## 4. Imagens e instâncias no LXD

```bash
lxc image list images:alpine
lxc launch images:alpine/3.22 lab-alpine
lxc list
```

A listagem consulta o remoto `images:`; não significa que todas as imagens foram baixadas. `launch` cria e inicia uma instância; `lxc list` mostra estado, rede, tipo e snapshots. Em um container em execução, `RUNNING` indica estado, mas não comprova que uma aplicação específica está saudável.

**Alias** é um nome amigável, como `alpine/3.22`; um **fingerprint** identifica conteúdo específico de uma imagem. Aliases podem passar a apontar para uma nova imagem; consulte a listagem atual e selecione o tipo e arquitetura desejados. Um prefixo de fingerprint exibido pode ser usado se identificar a imagem sem ambiguidade.

No laboratório, o alias com sufixo `/x86_64` não foi encontrado; o alias exibido sem esse sufixo funcionou. `x86_64` na coluna de arquitetura não garante que o mesmo texto exista como parte do alias. Resultados vazios com filtros também não provam ausência da imagem.

```bash
lxc exec lab-alpine -- /bin/sh
ps
uname -a
exit
```

Dentro do Alpine, `ps` pode apresentar `init`, syslog e outros processos. `uname -a` mostra o kernel Linux do host efetivo; o ambiente Alpine dentro do container não traz seu próprio kernel. `exit` fecha o shell, mas não para a instância.

Para encerrar o laboratório quando os dados não forem mais necessários:

```bash
lxc stop lab-alpine
lxc list
lxc delete lab-alpine
```

Remover uma instância remove seu armazenamento local associado; avalie os dados e snapshots antes de executar. Os nomes e versões são exemplos.

## 5. Docker Engine e Docker Inc.

**Docker Inc.** é a empresa. **Docker Engine** é a plataforma cliente-servidor com o cliente `docker`, API e daemon `dockerd`; o daemon coordena os componentes envolvidos no ciclo de vida de imagens e containers. **Docker Desktop** é um produto que reúne Engine e outras ferramentas em uma experiência integrada.

```mermaid
flowchart LR
    A["docker CLI"] --> B["Docker API"]
    B --> C["dockerd"]
    C --> D["Runtime e containers"]
```

O daemon normalmente opera com privilégios elevados no Linux, mas há modo **rootless**, no qual daemon e containers funcionam sem privilégios de root. Uma indisponibilidade do daemon impede operações de gerenciamento; o efeito nos containers existentes depende da configuração, como `live-restore`. O ecossistema citado inclui Desktop, Hub, Scout e ferramentas associadas. Recursos comerciais e políticas podem mudar.

## 6. rkt (Rocket)

O rkt, iniciado pela CoreOS, foi uma alternativa ao Docker com foco em segurança e padrões abertos, sem exigir um daemon central permanente. O repositório oficial está arquivado e o projeto foi encerrado. Estude-o como referência histórica; não o trate como escolha atual para novos sistemas.

## 7. CRI-O

**CRI-O** implementa a **CRI** do Kubernetes e integra runtimes compatíveis com a OCI. Sua função é viabilizar o ciclo de vida de containers solicitado pelo Kubernetes, em vez de ser uma substituição direta da experiência completa de desenvolvimento do Docker Desktop.

```mermaid
flowchart LR
    A["Kubernetes: kubelet"] --> B["CRI"]
    B --> C["CRI-O"]
    C --> D["Runtime OCI"]
    D --> E["Processos isolados"]
```

Isso complementa o que se aprende sobre `containerd` e `runc`: os componentes podem ocupar camadas diferentes; o diagrama é um fluxo conceitual e não descreve todas as alternativas de implementação.

## 8. Podman

Podman é uma ferramenta para gerenciar imagens, containers e pods sem exigir um daemon central permanente para a operação local comum. Isso não significa ausência de processos auxiliares ou serviços opcionais. Ele pode operar em modo **rootless** ou com privilégios, conforme a configuração.

Podman trabalha com imagens OCI e usa Containerfiles/Dockerfiles em muitos fluxos, mas recursos, redes, permissões, APIs e opções variam: compatibilidade de comandos não garante comportamento idêntico em todos os projetos.

Um **pod** agrupa containers que compartilham determinados namespaces e recursos, frequentemente a rede. O compartilhamento depende da configuração; não se deve assumir que todos os namespaces são compartilhados.

## 9. Docker vs Podman

| Aspecto | Docker | Podman |
| --- | --- | --- |
| Arquitetura | Cliente e daemon `dockerd` | Operação local usual sem daemon central permanente |
| Privilégios | Daemon tradicionalmente root; modo rootless disponível | Pode executar rootless ou rootful |
| Imagens e build | Dockerfiles e imagens OCI | Containerfiles/Dockerfiles e imagens OCI, sujeito a diferenças |
| Compose | Docker Compose | `podman compose` usa provedor Compose externo; suporte varia |
| Pods | Engine não fornece o mesmo conceito nativo do Podman | Suporta pods com compartilhamentos configuráveis |
| Orquestração | Docker Swarm; pode integrar Kubernetes | Recursos para trabalhar com pods e YAML de Kubernetes; não é substituto completo de orquestrador |
| Desktop e plataformas | Docker Desktop para plataformas suportadas | Podman Desktop e máquina Linux para fluxos em Windows/macOS; suporte depende da plataforma |
| Desempenho | Depende do ambiente e workload | Depende do ambiente e workload |

O slide sugere possível vantagem de desempenho do Podman devido ao daemon. Isso é uma hipótese dependente de teste, não uma conclusão universal. Compare tempo de build, latência, CPU, memória, rede e confiabilidade nas mesmas condições.

## 10. Exemplos de comandos

Os comandos a seguir são apenas exemplos equivalentes em intenção, não uma garantia de equivalência completa. Exigem a ferramenta correspondente já instalada e configurada; imagens podem mudar e portas podem estar ocupadas.

```bash
docker run -d --name web -p 8080:80 nginx
podman run -d --name web -p 8080:80 nginx
```

Os comandos são alternativas: não os execute simultaneamente na mesma porta sem ajustar os nomes e a publicação. Para inspecionar:

```bash
docker ps
podman ps
```

Um projeto Compose real precisa ser testado com o provedor e a versão disponíveis no ambiente. No Docker, fazer parte do grupo `docker` concede privilégios amplos sobre o daemon; rootless reduz certos riscos, mas não elimina a necessidade de revisar permissões e imagens.

## 11. Perguntas e exercício de revisão

1. Qual a diferença entre LXC, LXD e o cliente `lxc`?
2. Qual é a diferença entre alias e fingerprint de uma imagem?
3. O que significa observar o kernel Linux do host dentro de um container Alpine?
4. Qual papel o daemon desempenha no Docker? O que muda no modelo local do Podman?
5. Rootless significa ausência de qualquer risco de segurança?
6. CRI e OCI padronizam exatamente a mesma interface?
7. Por que `podman compose` não deve ser presumido equivalente em todos os cenários?

**Exercício complementar:** em ambiente de testes, compare os comandos de listar e executar containers das ferramentas que já estiverem instaladas; confirme arquitetura, rede e usuário, sem usar a mesma porta simultaneamente. Para a prática LXD, consulte os processos com `lxc exec ... -- ps` e depois pare a instância de teste. Não instale ferramentas extras sem necessidade.

## 12. Leitura e referências

**Livro Full Cycle**, capítulo *Introdução à Arquitetura de Software*, seção *Fácil instalação*, páginas impressas 48-49: padronização de ambientes e configuração; capítulo *Características*, seção *Automação de infraestrutura*, páginas 254-255: automação de infraestrutura em sistemas distribuídos. São conexões conceituais, não tutoriais de runtime. Containers Linux compartilham o kernel do host Linux efetivo.

- [Docker Engine](https://docs.docker.com/engine/)
- [Docker rootless](https://docs.docker.com/engine/security/rootless/)
- [Podman](https://docs.podman.io/en/latest/markdown/podman.1.html)
- [Podman Compose](https://docs.podman.io/en/latest/markdown/podman-compose.1.html)
- [CRI-O](https://cri-o.io/)
- [LXD Documentation](https://documentation.ubuntu.com/lxd/)
- [LXC](https://linuxcontainers.org/lxc/)
- [rkt - projeto arquivado](https://github.com/rkt/rkt)
- [OCI Specifications](https://opencontainers.org/)

As versões, aliases e compatibilidades devem ser verificadas no ambiente e na documentação atual. Exemplos não executados na prática da aula são identificados como complementares.
