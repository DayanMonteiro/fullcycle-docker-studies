# Módulo 3 --- OCI, runc e containerd na prática

> Formação: Full Cycle 4.0\
> Trilha: Docker e Containers\
> Curso: Containers Deep Dive\
> Módulo: OCI e runc e containerd na prática

## Objetivo do módulo

Compreender como padrões e runtimes de containers se relacionam abaixo
da camada de abstração oferecida pelo Docker, conectando a OCI, o
`containerd`, o `runc` e os recursos nativos do kernel Linux.

Ao final do módulo, a ideia central é compreender o seguinte fluxo:

``` text
OCI specifications
        ↓
containerd
        ↓
shim + runc
        ↓
container process
        ↓
Linux kernel
 ├─ namespaces
 └─ cgroups
```

> **Nota do mentor:** esse fluxo é uma representação didática comum. A
> arquitetura exata pode variar conforme runtime, configuração e
> plataforma.

------------------------------------------------------------------------

# 1. OCI --- Open Container Initiative

## Conteúdo oficial --- síntese

A **Open Container Initiative (OCI)** é um projeto de padronização do
ecossistema de containers sob governança da Linux Foundation. Ela surgiu
em 2015 com participação de empresas como Docker e CoreOS.

Seu objetivo é definir padrões abertos que permitam interoperabilidade
entre ferramentas do ecossistema de containers.

A OCI mantém três especificações centrais:

  -----------------------------------------------------------------------
  Especificação                       Responsabilidade
  ----------------------------------- -----------------------------------
  Runtime Specification               Define como um container deve ser
                                      configurado e executado a partir de
                                      um filesystem bundle

  Image Specification                 Define o formato de imagens OCI,
                                      manifests, layers e configuração

  Distribution Specification          Define APIs para distribuição de
                                      imagens e conteúdo através de
                                      registries
  -----------------------------------------------------------------------

## Runtime Specification

A Runtime Specification descreve como executar um filesystem bundle.

Um bundle normalmente possui:

``` text
bundle/
├── config.json
└── rootfs/
```

O `config.json` descreve aspectos como:

-   processo inicial;
-   argumentos;
-   variáveis de ambiente;
-   usuário;
-   mounts;
-   namespaces;
-   hostname;
-   limites e configurações Linux.

## Image Specification

Define como uma imagem compatível com OCI é estruturada.

Conceitos importantes:

-   manifest;
-   layers;
-   configuração;
-   filesystem;
-   comandos;
-   variáveis de ambiente.

## Distribution Specification

Define a comunicação utilizada para distribuir conteúdo OCI através de
registries.

### Modelo mental

``` text
OCI = contrato / especificação
runc = implementação de runtime compatível com esse contrato
```

Uma analogia útil para quem vem de TypeScript:

``` ts
interface ContainerRuntimeSpecification {
  create(): void;
  start(): void;
}
```

A interface define o contrato; uma implementação concreta executa o
comportamento.

> **Complemento do mentor:** compatibilidade OCI melhora a
> interoperabilidade, mas não significa portabilidade absoluta.
> Arquitetura de CPU, kernel, permissões e dependências continuam
> relevantes.

------------------------------------------------------------------------

# 2. containerd e runc

## Visão geral

`containerd` e `runc` trabalham em níveis diferentes.

``` text
Docker CLI
    ↓
dockerd
    ↓
containerd
    ↓
shim / runc
    ↓
container process
    ↓
Linux kernel
```

## containerd

O `containerd` é um runtime/gerenciador de containers de nível mais alto
que o `runc`.

Entre suas responsabilidades estão:

-   gerenciamento de imagens;
-   armazenamento;
-   criação e gerenciamento de containers;
-   execução de tasks;
-   acompanhamento do ciclo de vida;
-   integração via APIs;
-   integração com Kubernetes através de CRI.

O projeto nasceu dentro do Docker e posteriormente tornou-se um projeto
independente da CNCF.

### Componentes apresentados no módulo

-   daemon com API gRPC;
-   client;
-   image storage;
-   execução;
-   primitivas relacionadas ao ambiente de containers;
-   CRI plugin.

> **Complemento do mentor:** networking pode envolver plugins e outros
> componentes. Não é correto imaginar que toda a responsabilidade de
> rede esteja necessariamente concentrada no `containerd`.

------------------------------------------------------------------------

# 3. runc

O `runc` é um runtime OCI de baixo nível.

Sua responsabilidade principal é trabalhar próximo aos mecanismos do
Linux para criar e executar o processo isolado descrito por uma
configuração OCI.

Ele utiliza recursos como:

``` text
runc
 ↓
Linux kernel
 ├─ namespaces
 ├─ cgroups
 ├─ mounts
 ├─ capabilities
 └─ processes
```

O `runc` surgiu a partir de tecnologia do Docker e tornou-se a
implementação de referência da OCI Runtime Specification.

## Relação com o primeiro módulo

No primeiro módulo do curso, mecanismos de isolamento foram manipulados
manualmente:

``` bash
sudo unshare -p -m -n -f --mount-proc bash
```

Nesse caso, namespaces foram criados diretamente.

Com `runc`, uma configuração declarativa descreve o ambiente:

``` json
{
  "linux": {
    "namespaces": [
      { "type": "pid" },
      { "type": "network" },
      { "type": "ipc" },
      { "type": "uts" },
      { "type": "mount" }
    ]
  }
}
```

O runtime transforma essa configuração em operações sobre os mecanismos
do kernel.

### Conexão conceitual

``` text
unshare + cgroups manualmente
          ↓
entendimento dos mecanismos Linux

config.json + runc
          ↓
runtime automatizando esses mecanismos
```

> **Complemento do mentor:** o `runc` também possui comandos
> relacionados ao ciclo de vida. A diferença relevante é que
> `containerd` oferece uma camada mais ampla e persistente de
> gerenciamento, enquanto `runc` permanece focado na execução OCI de
> baixo nível.

------------------------------------------------------------------------

# 4. containerd vs runc

  -----------------------------------------------------------------------
  Característica          containerd              runc
  ----------------------- ----------------------- -----------------------
  Nível                   Mais alto               Baixo nível

  Imagens                 Gerencia                Não é seu foco

  Containers              Gerencia                Cria/executa containers
                          metadados/ciclo de vida OCI

  Tasks/processos         Gerencia                Executa diretamente

  OCI                     Utiliza runtimes OCI    Implementação de
                                                  referência

  Execução Linux          Delega ao runtime       Interage diretamente
                                                  com mecanismos Linux

  Uso típico              Docker, Kubernetes e    Componente interno de
                          infraestrutura          stacks de containers
  -----------------------------------------------------------------------

### Modelo mental

``` text
containerd = gerente
runc       = executor de baixo nível
kernel     = fornece os mecanismos reais
```

------------------------------------------------------------------------

# 5. Instalação e configuração do runc

## Dependências apresentadas

``` bash
sudo apt-get update
sudo apt-get install -y containerd curl
```

Durante a prática, um erro de digitação possível foi identificado:

``` text
containered  ❌
containerd   ✅
```

O `apt` procura literalmente pelo nome informado; portanto,
`containered` resulta em pacote não encontrado.

## Download do runc

O material utiliza um binário ARM64:

``` bash
curl -L https://github.com/opencontainers/runc/releases/download/v1.2.0/runc.arm64 -o runc
chmod +x runc
sudo mv runc /usr/local/bin/
```

### Atenção à arquitetura

O binário precisa corresponder à arquitetura do ambiente.

``` bash
uname -m
```

Mapeamento conceitual:

  Resultado / plataforma      Arquitetura esperada
  --------------------------- ----------------------
  `aarch64` / Apple Silicon   ARM64
  `x86_64`                    AMD64/x86-64

> **Contexto do curso:** o professor utiliza um MacBook baseado em ARM,
> por isso o exemplo usa `runc.arm64`. Isso não é um erro do material; é
> uma escolha dependente do ambiente.

Nunca copie um binário de arquitetura específica sem verificar a
arquitetura do sistema.

------------------------------------------------------------------------

# 6. Docker como apoio para obtenção do rootfs

No exercício, Docker é usado para facilitar a obtenção e exportação do
filesystem da imagem Alpine.

``` bash
sudo docker pull alpine

mkdir rootfs

CONTAINER_ID=$(sudo docker create alpine)

sudo docker export $CONTAINER_ID | sudo tar -C rootfs -xvf -
```

O objetivo não é usar o Docker para executar o container final, mas
aproveitar sua capacidade de manipular imagens.

O resultado é um filesystem semelhante a:

``` text
rootfs/
├── bin/
├── dev/
├── etc/
├── lib/
├── proc/
├── root/
├── sbin/
├── sys/
└── usr/
```

------------------------------------------------------------------------

# 7. OCI bundle e config.json

O `runc` trabalha com um **bundle OCI**.

Estrutura recomendada:

``` text
bundle/
├── config.json
└── rootfs/
```

A especificação inicial pode ser criada com:

``` bash
runc spec
```

Exemplo simplificado:

``` json
{
  "ociVersion": "1.0.2",
  "process": {
    "terminal": true,
    "user": {
      "uid": 0,
      "gid": 0
    },
    "args": ["sh"],
    "env": [
      "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
    ],
    "cwd": "/",
    "noNewPrivileges": true
  },
  "root": {
    "path": "rootfs",
    "readonly": true
  },
  "hostname": "meucontainer",
  "mounts": [
    {
      "destination": "/proc",
      "type": "proc",
      "source": "proc"
    }
  ],
  "linux": {
    "namespaces": [
      { "type": "pid" },
      { "type": "network" },
      { "type": "ipc" },
      { "type": "uts" },
      { "type": "mount" }
    ]
  }
}
```

## Atenção à localização do config.json

Se a configuração contém:

``` json
"root": {
  "path": "rootfs"
}
```

uma organização coerente é:

``` text
bundle/
├── config.json
└── rootfs/
```

e o `runc` deve ser chamado a partir do diretório do bundle.

Se `config.json` for criado **dentro** de `rootfs/` mantendo
`"path": "rootfs"`, o caminho relativo apontará para outro `rootfs`
abaixo dele.

> **Complemento do mentor:** essa é uma inconsistência possível ao
> seguir literalmente uma sequência de `cd rootfs` + `runc spec`. O
> conceito importante é entender que `root.path` é interpretado em
> relação ao bundle/configuração utilizada.

------------------------------------------------------------------------

# 8. Executando um container diretamente com runc

Com o bundle preparado:

``` bash
sudo runc run meucontainer
```

O comando cria e inicia o container identificado como `meucontainer`.

Em outro terminal:

``` bash
sudo runc list
```

É possível inspecionar processos:

``` bash
ps aux | grep meucontainer
```

E enviar um sinal para o container:

``` bash
sudo runc kill meucontainer KILL
```

## O que acontece conceitualmente

``` text
config.json
    +
rootfs/
    ↓
  runc
    ↓
configura namespaces
configura mounts
aplica recursos/configurações
inicia processo
    ↓
container
```

O container continua sendo, em essência, um processo Linux executado sob
isolamento e controle do kernel.

------------------------------------------------------------------------

# 9. Executando containers com containerd

## Iniciando o serviço

``` bash
sudo systemctl start containerd
```

## Listando tasks

``` bash
sudo ctr tasks list
```

Uma distinção importante:

``` text
Container = configuração/metadados conhecidos pelo containerd
Task      = processo em execução associado ao container
```

Por isso `ctr tasks list` observa as **tasks em execução**.

## Obtendo uma imagem

``` bash
sudo ctr image pull docker.io/library/alpine:latest
```

Aqui `ctr` é o cliente CLI utilizado para conversar com o `containerd`.

## Criando e executando

``` bash
sudo ctr run --rm -t docker.io/library/alpine:latest meucontainer /bin/sh
```

Elementos principais:

  Parte       Função
  ----------- ------------------------------------
  `ctr run`   cria e executa
  `--rm`      remove o container após a execução
  `-t`        cria um terminal
  imagem      `docker.io/library/alpine:latest`
  ID          `meucontainer`
  processo    `/bin/sh`

Depois:

``` bash
sudo ctr tasks list
```

permite observar a task enquanto estiver ativa.

## Encerrando uma task

O material introduz o uso de:

``` text
ctr task kill
```

para enviar um sinal a uma task.

> **Observação sobre o material fornecido:** o trecho oficial
> disponibilizado termina após introduzir `ctr task kill`, sem
> apresentar o comando completo. Ele não é completado aqui como se
> fizesse parte do conteúdo oficial.

------------------------------------------------------------------------

# 10. Como as peças se conectam

## Visão em camadas

``` text
┌─────────────────────────────────────────┐
│ Docker / Kubernetes / outras ferramentas│
└────────────────────┬────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────┐
│               containerd                │
│ images • containers • tasks • lifecycle │
└────────────────────┬────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────┐
│                  runc                   │
│        low-level OCI runtime            │
└────────────────────┬────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────┐
│              Linux Kernel               │
│ namespaces • cgroups • mounts • process │
└─────────────────────────────────────────┘
```

A **OCI** fica transversalmente nessa arquitetura ao definir contratos e
formatos que permitem interoperabilidade.

## Do Docker CLI ao processo

Um fluxo simplificado comum:

``` text
docker run alpine
       ↓
Docker CLI
       ↓
dockerd
       ↓
containerd
       ↓
shim + runc
       ↓
Linux process
       ↓
namespaces + cgroups
```

Essa visão explica por que Docker não é sinônimo de container.

Docker oferece uma plataforma e experiência de desenvolvimento em um
nível superior; abaixo dela existem componentes especializados e
mecanismos nativos do Linux.

------------------------------------------------------------------------

# 11. Conexão com engenharia de software

## Abstração em camadas

A arquitetura estudada é um exemplo real de **separation of concerns**.

``` text
Docker       → experiência/plataforma de alto nível
containerd   → gerenciamento
runc         → execução OCI
Linux        → mecanismos fundamentais
```

Cada camada possui uma responsabilidade mais específica.

Isso é semelhante a uma aplicação:

``` text
Controller
    ↓
Application Service
    ↓
Repository
    ↓
Database Driver
    ↓
Operating System
```

Entender as camadas inferiores facilita diagnosticar problemas quando
uma abstração superior falha.

## Aplicação no mercado

Esse conhecimento é especialmente útil em:

-   troubleshooting de Docker;
-   Kubernetes;
-   plataformas de containers;
-   DevOps e SRE;
-   segurança de containers;
-   investigação de processos e isolamento;
-   construção e operação de infraestrutura.

Para desenvolvimento frontend cotidiano, normalmente não é necessário
operar `runc` diretamente. Para um engenheiro que deseja atuar em
backend, arquitetura, infraestrutura e Kubernetes, compreender essas
camadas reduz a dependência de abstrações.

------------------------------------------------------------------------

# 12. Pontos de atenção

## OCI não executa containers

OCI define **especificações**. Ela não é um runtime.

``` text
OCI → especifica
runc → implementa/executa
```

## Container não é uma VM

O container utiliza o kernel Linux do ambiente onde está sendo
executado.

``` text
Container
   ↓
isolated process
   ↓
host Linux kernel
```

## containerd não é runc

`containerd` possui responsabilidades mais amplas de gerenciamento.

`runc` é o runtime OCI de baixo nível utilizado para criar/executar o
ambiente do processo.

## runc não é a única possibilidade

A arquitetura pode utilizar outros runtimes compatíveis. O fluxo
apresentado representa uma configuração comum e didaticamente
importante.

## Arquitetura de CPU importa

ARM64 e x86-64 exigem binários compatíveis.

Sempre valide:

``` bash
uname -m
```

------------------------------------------------------------------------

# 13. Checklist de compreensão

Ao revisar este módulo, você deve conseguir explicar sem consultar o
material:

-   [ ] O que é OCI e por que ela existe.
-   [ ] A diferença entre Runtime, Image e Distribution Specifications.
-   [ ] O papel do `runc`.
-   [ ] O papel do `containerd`.
-   [ ] A diferença entre `containerd` e `runc`.
-   [ ] Como namespaces e cgroups se conectam ao runtime.
-   [ ] O que é um OCI bundle.
-   [ ] Para que serve `config.json`.
-   [ ] O que é `rootfs`.
-   [ ] A diferença entre container e task no `containerd`.
-   [ ] Por que um binário ARM64 não deve ser usado indiscriminadamente
    em x86-64.
-   [ ] Por que Docker não é sinônimo de container.

------------------------------------------------------------------------

# 14. Exercícios de fixação

## Exercício 1 --- Explique a arquitetura

Sem consultar o diagrama, explique o caminho aproximado de:

``` bash
docker run alpine
```

até o processo chegar ao kernel Linux.

## Exercício 2 --- OCI

Explique a diferença entre:

``` text
OCI Runtime Specification
OCI Image Specification
OCI Distribution Specification
```

e dê um exemplo do problema resolvido por cada uma.

## Exercício 3 --- runc vs containerd

Imagine que um colega afirma:

> "containerd e runc são praticamente a mesma coisa."

Explique por que a afirmação está incorreta.

## Exercício 4 --- Diagnóstico

Você encontra este comando em um tutorial:

``` bash
curl .../runc.arm64
```

Antes de executá-lo, qual comando você utilizaria e o que precisa
verificar?

## Exercício 5 --- Conectando com namespaces

Explique a relação entre:

``` bash
unshare -p -m -n
```

e os namespaces declarados dentro de um `config.json` OCI.

------------------------------------------------------------------------

# 15. Perguntas para avaliação

1.  OCI é uma ferramenta, runtime ou conjunto de especificações?
2.  Qual problema a padronização OCI resolve?
3.  Por que `runc` é considerado um runtime de baixo nível?
4.  Qual é a vantagem de ter `containerd` separado de `runc`?
5.  O que aconteceria conceitualmente se não existissem namespaces?
6.  Qual é a função de `rootfs`?
7.  Qual é a função de `config.json`?
8.  Por que `ctr tasks list` e uma lista de containers representam
    conceitos diferentes?
9.  Por que a arquitetura do processador importa ao baixar o binário do
    `runc`?
10. Onde entram cgroups na execução de um container?

------------------------------------------------------------------------

# 16. Resumo para revisão rápida

``` text
OCI
 ├─ Runtime Spec
 ├─ Image Spec
 └─ Distribution Spec

containerd
 ├─ images
 ├─ containers
 ├─ tasks
 ├─ storage
 └─ lifecycle
       ↓
      runc
       ↓
OCI bundle
 ├─ config.json
 └─ rootfs/
       ↓
Linux kernel
 ├─ namespaces
 ├─ cgroups
 ├─ mounts
 └─ processes
```

**Frase-chave do módulo:**

> Um container não é uma máquina virtual: é um processo executado com
> isolamento e controle fornecidos pelo kernel, enquanto padrões e
> runtimes organizam e automatizam essa execução.

------------------------------------------------------------------------

## Referências técnicas para aprofundamento

Conteúdo complementar recomendado para consulta futura:

-   Open Container Initiative --- Runtime Specification
-   Open Container Initiative --- Image Specification
-   Open Container Initiative --- Distribution Specification
-   runc --- projeto OpenContainers
-   containerd --- documentação oficial
-   containerd `ctr` CLI
-   Linux namespaces e cgroups

> Estas referências são **complementares** e não representam aulas
> adicionais da grade oficial da formação.
