# Módulo 01 — Introdução aos Containers e Docker

> Full Cycle 4.0 | Docker e Containers | Docker na prática | 02.01.01

Material de revisão consolidado a partir do resumo oficial do capítulo e dos conceitos trabalhados durante as aulas e revisões. Os esclarecimentos e exemplos adicionais estão identificados como complementos técnicos.

## 1. Fundamentos de containers

Um **container** é uma unidade padronizada de software que reúne uma aplicação e suas dependências, proporcionando um ambiente de execução consistente, isolado e reproduzível. A imagem define o estado inicial do sistema de arquivos e as dependências necessárias à execução.

### Características principais

- **Imutabilidade:** imagens são compostas por camadas somente leitura e podem ser versionadas.
- **Isolamento:** processos, sistema de arquivos e rede podem ser isolados dos demais containers.
- **Leveza:** containers executam como processos, sem precisar inicializar um sistema operacional completo para cada instância.
- **Compartilhamento do kernel:** containers compartilham o kernel do ambiente Linux em que executam.
- **Ilusão de sistema operacional próprio:** namespaces oferecem visões isoladas dos recursos; cgroups permitem controlar o consumo de recursos.
- **Visibilidade limitada:** por padrão, processos de um container não enxergam os processos de outros namespaces PID.
- **Inicialização rápida:** favorece a criação de ambientes temporários, escalabilidade e entrega contínua.
- **Consistência:** reduz o problema conhecido como “na minha máquina funciona”.
- **Predominância no Linux:** a tecnologia Docker surgiu aproveitando mecanismos nativos do kernel Linux.

### Complemento técnico — imagem versus container

| Imagem | Container |
|---|---|
| Modelo imutável de execução | Instância criada a partir de uma imagem |
| Camadas somente leitura | Pode possuir uma camada gravável |
| Pode ser distribuída em um registry | Pode estar em execução ou parado |

Uma imagem pode originar diversos containers independentes. Alterações na camada gravável não modificam a imagem original. A portabilidade depende da compatibilidade do sistema operacional, arquitetura de CPU e runtime; configurações externas também podem variar. Tags podem apontar para imagens diferentes ao longo do tempo.

## 2. Containers vs. máquinas virtuais

Uma máquina virtual (VM) virtualiza hardware por meio de um hypervisor e executa seu próprio sistema operacional, incluindo um kernel independente. Containers isolam processos e compartilham o kernel, reduzindo o overhead.

| Característica | Máquinas virtuais | Containers |
|---|---|---|
| Kernel | Próprio por VM | Compartilhado |
| Isolamento | Virtualização de hardware | Isolamento de processos e recursos |
| Consumo de recursos | Geralmente maior | Geralmente menor |
| Inicialização | Geralmente mais lenta | Geralmente mais rápida |
| Densidade | Menor em condições comparáveis | Maior em condições comparáveis |

### Complemento técnico — arquitetura

```text
Máquinas virtuais             Containers Linux
App A       App B             App A       App B
Guest OS    Guest OS          Container A Container B
Kernel A    Kernel B          Runtime de containers
Hypervisor                    Kernel Linux compartilhado
Hardware                      Hardware ou VM
```

VMs e containers não são tecnologias excludentes. Em ambientes de nuvem, é comum executar vários containers dentro de uma VM. O tempo de inicialização e o consumo de recursos dependem da aplicação e da infraestrutura. Uma VM pode executar várias aplicações; containers não constituem uma barreira de segurança absoluta.

## 3. Container runtimes e mecanismos do Linux

Um **container runtime** é um componente responsável por operações relacionadas à execução de containers. O Docker oferece uma plataforma mais ampla, que utiliza runtimes internamente.

O LXC, surgido em 2008, antecede o Docker e demonstra que a containerização Linux já existia antes de 2013. Docker e Podman são exemplos de ferramentas do ecossistema de containers.

### Namespaces e cgroups

| Mecanismo | Responsabilidade |
|---|---|
| Namespaces | Isolar a visão dos recursos do sistema |
| Cgroups | Controlar, contabilizar e limitar recursos |

**Complemento técnico:** namespaces PID isolam a visão dos processos; network namespaces isolam interfaces e configurações de rede; mount namespaces isolam a visão dos pontos de montagem. Cgroups permitem controlar CPU e memória, entre outros recursos. Limites não são necessariamente impostos por padrão: precisam ser configurados conforme a necessidade.

Regra de revisão: **Namespaces = isolamento. Cgroups = controle de recursos.**

## 4. História e arquitetura do Docker

Em 2013, a dotCloud, empresa de Platform as a Service (PaaS), apresentou o Docker, inicialmente desenvolvido para facilitar a implantação de aplicações. A abertura do código impulsionou sua adoção pela comunidade. A empresa passou a concentrar esforços na tecnologia e tornou-se Docker Inc.

### Docker Engine, Docker CE e Docker Desktop

- **Docker Engine:** tecnologia de criação e gerenciamento de containers, com daemon, API e cliente CLI.
- **Docker CE (Community Edition):** denominação histórica da edição comunitária do Engine.
- **Docker Desktop:** produto integrado que reúne Engine, CLI, Compose e ferramentas adicionais para desenvolvimento local. Está disponível também para Linux, além de Windows e macOS. Não é integralmente open source; seu licenciamento depende das condições de uso.

O Docker oferece gerenciamento de imagens, containers, redes e volumes, além da construção de imagens. Redes permitem comunicação entre serviços; volumes permitem persistir dados independentemente do ciclo de vida de um container.

### Arquitetura cliente-servidor

```text
Developer
    |
Docker CLI (docker run nginx)
    |
Docker API
    |
dockerd (Docker daemon)
    |
containerd
    |
runc
    |
Linux kernel (namespaces + cgroups)
    |
Container process
```

- **Docker CLI:** recebe comandos do usuário e envia solicitações à API.
- **Docker API:** interface de comunicação entre cliente e daemon.
- **dockerd:** gerencia imagens, containers, redes e volumes.
- **containerd:** runtime de nível mais alto que gerencia o ciclo de vida dos containers.
- **runc:** runtime de baixo nível que cria e inicia processos containerizados conforme a especificação OCI.

**Complemento técnico:** em uma analogia com frontend, a CLI exerce papel semelhante ao cliente HTTP, a API representa o contrato de comunicação e o daemon atua como serviço backend. A CLI não executa diretamente o processo da aplicação.

### Disponibilidade e segurança

O daemon pode representar um ponto único de falha (SPoF) para operações de gerenciamento. Entretanto, uma falha do daemon não implica necessariamente a interrupção imediata de todos os containers. O recurso live-restore pode manter containers em execução em determinadas condições.

No modo tradicional (rootful), o daemon possui privilégios elevados. No modo rootless, daemon e containers podem executar sem privilégios de root no host Linux, reduzindo riscos. Isso não elimina a necessidade de outras medidas de segurança. A execução de um processo como usuário não root dentro do container é uma medida distinta do modo rootless do daemon.

## 5. Open Container Initiative (OCI)

Criada em 2015 com participação da Docker e outras empresas, a OCI estabelece padrões abertos para promover interoperabilidade, neutralidade e portabilidade, reduzindo a dependência de fornecedores específicos.

### Complemento técnico — especificações

- **Image Specification:** formato e estrutura de imagens.
- **Runtime Specification:** requisitos para executar containers.
- **Distribution Specification:** distribuição de conteúdo de imagens por registries.

O runc é um projeto associado à OCI; o containerd é um projeto da CNCF. Eles desempenham papéis diferentes na arquitetura. A padronização permite que ferramentas distintas trabalhem com formatos compatíveis, respeitando requisitos de plataforma e arquitetura.

## 6. Docker Inc. e ecossistema

A aula sobre Docker Inc. destaca a produtividade do desenvolvedor, especialmente o ciclo local de desenvolvimento (Inner Loop), e a oferta de ferramentas comerciais e contribuições open source.

### Inner Loop e Outer Loop

**Complemento técnico:** o Inner Loop envolve escrever código, construir, executar, testar e depurar localmente. O Outer Loop envolve integração, pipelines, validações compartilhadas, entrega e operação. O Docker contribui para ambos, embora a aula enfatize a produtividade local.

| Ferramenta | Finalidade |
|---|---|
| Docker Hub | Registry de imagens públicas e privadas; inclui imagens oficiais e publishers verificados |
| Docker Build Cloud | Builds remotos, inclusive para arquiteturas como ARM64 e AMD64 |
| Docker Scout | Análise de componentes e vulnerabilidades de imagens |
| Docker AI | Iniciativas de integração de IA ao ecossistema Docker |
| Tilt | Automação do ciclo local de desenvolvimento com Kubernetes |
| Testcontainers | Testes de integração com dependências reais em containers temporários |
| Synchronized File Shares | Sincronização de arquivos para melhorar determinados fluxos de desenvolvimento |

A aula também aborda as aquisições de InfoSiftr, Tilt, AtomicJar (Testcontainers) e Mutagen.io. Essas iniciativas ilustram a expansão do ecossistema para além do Engine. Recursos, disponibilidade e condições comerciais podem mudar; não foram verificados neste material.

### Complemento técnico — aplicação em testes

Em um projeto de e-commerce, Testcontainers pode iniciar um PostgreSQL temporário para testar uma API com banco real, em vez de substituir toda a dependência por mocks. Isso complementa testes unitários e ferramentas como Jest, React Testing Library e MSW; não os substitui.

Docker Scout auxilia a identificação de vulnerabilidades, mas não substitui uma estratégia completa de segurança. Build Cloud pode acelerar builds dependendo da infraestrutura, cache e projeto. Kubernetes é um orquestrador de containers, não simplesmente um Docker distribuído.

## 7. Instalação e validação no Windows

Ambiente adotado: Windows 11, PowerShell, VS Code e Docker Desktop. A instalação no Mac foi dispensada por não se aplicar ao ambiente atual. Os comandos abaixo foram executados com sucesso durante a validação prática.

```powershell
docker --version
docker version
docker compose version
docker run hello-world
```

| Comando | Finalidade |
|---|---|
| docker --version | Exibir a versão da CLI |
| docker version | Exibir informações do Client e Server e verificar comunicação |
| docker compose version | Verificar disponibilidade do Compose |
| docker run hello-world | Criar e executar um container de teste |

O hello-world é um teste inicial de funcionamento. Se a imagem não estiver disponível localmente, o Docker tenta obtê-la do registry configurado. O container executa seu processo, imprime a mensagem de confirmação e termina.

## 8. Docker Desktop e WSL2

**Complemento técnico apresentado na mentoria:** WSL2 (Windows Subsystem for Linux 2) fornece um ambiente com kernel Linux em uma máquina virtual gerenciada. Quando Docker Desktop utiliza o backend WSL2, containers Linux executam nesse ambiente, e não diretamente no kernel Windows.

```text
Windows 11
  VS Code + PowerShell + Docker CLI
             |
       Docker Desktop
             |
       WSL2 / Linux kernel
             |
       Docker Engine + runtimes
             |
       Linux containers
```

É possível utilizar PowerShell e VS Code no Windows sem adotar uma distribuição Ubuntu como ambiente de desenvolvimento. O arquivo `.wslconfig`, localizado no perfil do usuário Windows, permite configurar recursos globais do WSL2, como memória e processadores. Não é necessário alterar esses limites sem avaliar o consumo real. O tutorial oficial de WSL2 e a instalação no Linux não tiveram conclusão confirmada neste registro; esta seção não pretende substituir seus conteúdos.

## 9. Síntese para revisão

- Imagem é o modelo; container é a instância.
- Containers compartilham kernel; VMs possuem kernel próprio.
- Namespaces isolam; cgroups controlam recursos.
- CLI solicita; API comunica; daemon gerencia; runtimes executam.
- OCI padroniza formatos e interfaces do ecossistema.
- Docker Desktop integra ferramentas para desenvolvimento local.
- Docker Hub distribui imagens; Scout analisa vulnerabilidades; Testcontainers auxilia testes de integração.
- WSL2 permite executar containers Linux no Windows com backend compatível.

## 10. Perguntas de revisão

1. Por que uma imagem imutável pode originar um container com arquivos modificados?
2. Qual é a principal diferença arquitetural entre uma VM e um container?
3. Qual mecanismo isola a visão dos processos? Qual limita o consumo de memória?
4. Qual é o caminho de uma solicitação desde a CLI até o runtime?
5. Por que a OCI reduz a dependência de fornecedores?
6. Como Testcontainers pode complementar testes de uma API?
7. Por que containers Linux precisam de um ambiente Linux no Windows?

## Referências

- Full Cycle 4.0 — Docker na prática, módulo Introdução e primeiros passos: resumo oficial do capítulo fornecido e anotações das aulas estudadas.
- [Docker Documentation](https://docs.docker.com/)
- [Docker Engine overview](https://docs.docker.com/engine/)
- [Docker — What is a container?](https://www.docker.com/resources/what-container/)
- [Open Container Initiative](https://opencontainers.org/)
- [Docker Rootless mode](https://docs.docker.com/engine/security/rootless/)
- [Docker Live restore](https://docs.docker.com/engine/daemon/live-restore/)
- [Docker Desktop WSL2](https://docs.docker.com/desktop/features/wsl/)
- [Microsoft — WSL configuration](https://learn.microsoft.com/windows/wsl/wsl-config)
- [Testcontainers](https://testcontainers.com/)

As referências externas são indicações de leitura complementar, não uma verificação online realizada para esta consolidação.

Repositorio Full Cycle - Guia/Tutorial rápido do WSL2 + Docker 
https://github.com/codeedu/wsl2-docker-quickstart/blob/main/README.md#liberar-mem%C3%B3ria-ram-do-wsl-2

