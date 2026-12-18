# 01 - Fundamentos de containers, namespaces e cgroups

**Full Cycle 4.0 · Containers Deep Dive · Módulo 01**

Guia técnico de consulta baseado nas aulas iniciais e no laboratório de isolamento e controle de recursos. Os exemplos usam Linux e cgroups v2; valores e identificadores são ilustrativos e devem ser verificados em cada execução.

## 1. Containers: o conceito essencial

Um container executa um ou mais processos em um ambiente configurado e isolado. No Linux, seus processos compartilham o kernel Linux do host efetivo e utilizam mecanismos como namespaces, cgroups e montagens. Imagens fornecem principalmente arquivos de espaço de usuário e instruções para executar a aplicação.

**Kernel** é o núcleo do sistema operacional, responsável por gerenciar processos, memória, dispositivos e outras funções. A imagem não leva um kernel Linux separado. No Docker Desktop, o host efetivo dos containers Linux é um ambiente Linux executado em uma VM ou no WSL 2.

```mermaid
flowchart LR
    A["Aplicação em container"] --> B["Processos isolados"]
    B --> C["Namespaces e cgroups"]
    C --> D["Kernel Linux"]
```

O Docker e outros runtimes reúnem esses mecanismos e adicionam recursos como imagens, rede e gerenciamento de ciclo de vida. Rodar `unshare` sozinho não reproduz toda a configuração nem todas as proteções de um container.

## 2. Container e máquina virtual

Uma **VM** (virtual machine) normalmente executa um sistema operacional convidado com seu próprio kernel, sobre um hipervisor. Containers compartilham o kernel do host efetivo e isolam processos. Em geral, containers exigem menos recursos e iniciam mais rapidamente, mas os resultados dependem da carga e da configuração.

```mermaid
flowchart TB
    A["Máquina física"] --> B["Hipervisor"]
    B --> C["VM com Linux"]
    C --> D["Kernel Linux"]
    D --> E["Container API"]
    D --> F["Container banco"]
```

As tecnologias são complementares: uma VM pode hospedar vários containers. O isolamento de uma VM normalmente utiliza uma fronteira adicional de virtualização; containers exigem configuração cuidadosa de permissões e segurança.

## 3. Glossário das siglas

- **PID - Process ID:** identificador de processo em um namespace de PID.
- **PPID - Parent Process ID:** identificador do processo pai na visão considerada.
- **CPU - Central Processing Unit:** unidade de processamento; neste material, limites são expressos em equivalentes de CPU lógica.
- **PID namespace:** visão isolada de processos e seus identificadores.
- **NET - network:** namespace de rede, com pilha e interfaces próprias.
- **MNT - mount:** namespace que define a visão das montagens.
- **UTS - UNIX Time-Sharing System:** namespace que isola, entre outras informações, o hostname.
- **IPC - Inter-Process Communication:** namespace de certos mecanismos de comunicação entre processos.
- **USER:** namespace que permite mapear identidades de usuários e grupos.
- **cgroups - control groups:** mecanismo para contabilizar, organizar e controlar recursos de grupos de processos.
- **OOM - out of memory:** condição de falta de memória; no cgroup, pode levar o kernel a encerrar processo quando não consegue atender à demanda.
- **MiB:** mebibyte, equivalente a 1.048.576 bytes. Difere de MB decimal, equivalente a 1.000.000 de bytes.
- **`/proc`:** sistema de arquivos virtual que expõe informações sobre processos e o kernel.

## 4. Processo, PID e namespace

Um programa é um conjunto de instruções; um processo é uma instância em execução. `node index.js` inicia um processo Node.js, enquanto um Bash aberto no terminal também é um processo. O comando `echo $$` mostra o PID do próprio Bash na visão desse terminal.

Um processo pode ter identificadores diferentes em namespaces de PID aninhados. Por exemplo, um Bash criado como PID 1 dentro de um namespace pode ser visto como PID 2149 pelo ambiente externo. **É o mesmo processo**, observado por duas visões diferentes. Os números externos mudam entre execuções.

```mermaid
flowchart LR
    A["Ubuntu: Bash PID 2149"] --> B["Mesmo processo"]
    B --> C["Namespace: Bash PID 1"]
```

O primeiro processo de um novo PID namespace ocupa uma posição especial como PID 1. Quando ele termina, os demais processos desse namespace são encerrados pelo kernel. O ambiente externo pode observar os processos internos, sujeito a permissões; a visão interna de PIDs não mostra processos do namespace ancestral.

## 5. O que namespaces e cgroups resolvem?

| Mecanismo | Pergunta principal | Exemplos |
| --- | --- | --- |
| Namespace | Que visão de certos recursos o processo recebe? | PIDs, rede, hostname, montagens |
| Cgroup | Como organizar, contabilizar e controlar recursos? | CPU, memória, quantidade de processos |

É um modelo mental útil, mas simplificado: limites dependem do controlador, da configuração, da hierarquia e de permissões. Segurança de containers também depende de outros mecanismos, como capacidades, seccomp e políticas de acesso.

## 6. Laboratório: criar namespaces com unshare

### Pré-requisitos e contexto

Execute os comandos em um **ambiente Linux de testes**, com sudo, `unshare`, `ps`, `pstree` e o utilitário `ip`. O WSL 2 com Ubuntu pode ser usado se as funcionalidades estiverem disponíveis. Uma sessão em Git Bash ou PowerShell deve primeiro entrar na distribuição Linux. Não use um servidor de produção como laboratório.

O `unshare` abaixo executa um shell administrativo e não isola todos os arquivos do host: evite alterar dados reais. As ações sobre cgroups neste guia pressupõem uma hierarquia **cgroup v2** gravável com controladores habilitados. Em sistemas gerenciados por systemd, prefira uma subárvore delegada ou ferramentas de gerenciamento; criar grupos na raiz pode falhar ou entrar em conflito com o gerenciador.

No terminal externo, confira a versão de montagem e controladores disponíveis:

```bash
stat -fc %T /sys/fs/cgroup
cat /sys/fs/cgroup/cgroup.controllers
cat /sys/fs/cgroup/cgroup.subtree_control
```

O valor `cgroup2fs` indica cgroups v2. A existência do controlador em `cgroup.controllers` não significa, por si só, que ele esteja habilitado para os filhos. Se a hierarquia for somente leitura ou os arquivos de CPU/memória não existirem, investigue delegação e disponibilidade antes de prosseguir; não altere configurações globais indiscriminadamente.

### Terminal A - iniciar o Bash isolado

```bash
sudo unshare -p -m -n -f --mount-proc bash
```

- `sudo`: executa com privilégios necessários no ambiente.
- `unshare`: prepara os namespaces solicitados.
- `-p`: novo namespace de PID para o processo filho.
- `-m`: novo namespace de montagens.
- `-n`: novo namespace de rede.
- `-f`: cria um processo filho para executar o programa.
- `--mount-proc`: monta `/proc` apropriado à visão de PID.
- `bash`: programa executado dentro dos namespaces.

Dentro do Terminal A:

```bash
echo $$
ps -ef
ip addr
```

O esperado é `echo $$` mostrar `1`, `ps` listar poucos processos e a rede apresentar sua própria interface de loopback (`lo`), normalmente iniciada como `DOWN`. O namespace de rede começa isolado e não tem acesso externo configurado pelo comando.

O mount namespace separa a visão das montagens; ele **não cria por si só um filesystem seguro e independente**. Como `/proc` é montado para o novo PID namespace, `ps` consegue ler a visão correspondente.

### Terminal B - identificar o PID externo

Em outro terminal, no mesmo ambiente Linux, fora do shell isolado:

```bash
ps -ef | grep '[u]nshare'
pstree -p <UNSHARE_PID>
```

Exemplo ilustrativo:

```text
unshare(2148)───bash(2149)
```

Aqui, `2148` é o PID externo de `unshare`; `2149` é o PID externo do Bash, que se enxerga como `1` no Terminal A. **Não copie esses números cegamente.** Se a sessão for recriada, identifique novamente o processo antes de qualquer alteração.

O PID externo também pode ser confirmado, ainda no Terminal B:

```bash
ps -p <BASH_HOST_PID> -o pid,ppid,cmd
```

Os marcadores `<UNSHARE_PID>` e `<BASH_HOST_PID>` representam valores a substituir, sem os sinais `<` e `>`.

## 7. Laboratório: criar e configurar um cgroup v2

### Criar o grupo

No Terminal B, em uma hierarquia adequada para o experimento:

```bash
sudo mkdir /sys/fs/cgroup/mycontainer
ls /sys/fs/cgroup/mycontainer
```

O Linux apresenta uma interface virtual para o cgroup; os arquivos são fornecidos pelo kernel. A localização na raiz é a usada na aula, mas não é universal: utilize uma subárvore delegada quando a máquina exigir. O diretório já existir não prova que é seguro reutilizá-lo; verifique seus processos e limites.

### Configurar CPU

```bash
echo "50000 100000" | sudo tee /sys/fs/cgroup/mycontainer/cpu.max
cat /sys/fs/cgroup/mycontainer/cpu.max
```

O primeiro número é a **quota** e o segundo é o **período**, ambos em microssegundos. A razão `50000 / 100000 = 0,5` limita o conjunto dos processos a aproximadamente meio núcleo lógico em média, em cada período de controle. Não reserva uma CPU nem representa metade da capacidade total da máquina. A quota é compartilhada pelo grupo; limites ancestrais podem ser mais restritivos.

```mermaid
flowchart LR
    A["Período: 100 ms"] --> B["Quota: 50 ms CPU"]
    B --> C["Limite: 0,5 CPU"]
```

### Configurar memória

```bash
echo "100M" | sudo tee /sys/fs/cgroup/mycontainer/memory.max
cat /sys/fs/cgroup/mycontainer/memory.max
```

`100M` equivale a **100 MiB** ou **104857600 bytes**. O limite pertence ao grupo como um todo. Quando a memória atinge o limite, o kernel tenta recuperá-la e pode ocorrer OOM no cgroup se não conseguir atender à demanda. `memory.current` inclui memória contabilizada de processos e outros tipos de memória do grupo; limites e swap dependem da configuração.

### Associar o Bash

Use o PID **externo atualizado** observado no Terminal B. O exemplo abaixo usa `2149` apenas para demonstrar a sintaxe:

```bash
echo "2149" | sudo tee /sys/fs/cgroup/mycontainer/cgroup.procs
cat /sys/fs/cgroup/mycontainer/cgroup.procs
cat /proc/2149/cgroup
```

Escrever em `cgroup.procs` move o processo para o grupo; processos criados por ele depois normalmente herdam o cgroup. Filhos que já existiam antes da mudança não são necessariamente movidos junto. O Bash isolado deve aparecer no grupo antes de iniciar o teste.

A ferramenta `tee` escreve no arquivo como root e também imprime o valor; `sudo echo ... > arquivo` não eleva o redirecionamento feito pelo shell.

## 8. Executar a carga e acompanhar os resultados

O utilitário `stress` pode ser instalado no ambiente Linux externo conforme o gerenciador de pacotes. Em Ubuntu:

```bash
sudo apt update
sudo apt install stress
stress --version
```

Como o network namespace criado acima não possui rede externa configurada, instale fora dele. Um mount namespace por si só não necessariamente esconde o executável instalado no filesystem compartilhado.

No **Terminal A**, primeiro confira `echo $$` e depois execute:

```bash
stress --cpu 2 --vm 1 --vm-bytes 80M --timeout 60
```

`--cpu 2` inicia dois workers de CPU; `--vm 1` inicia um worker de memória virtual; `--vm-bytes 80M` solicita cerca de 80 MiB para esse worker; `--timeout 60` encerra o teste após 60 segundos. O grupo tem limite total de 100 MiB, e o worker não é seu único consumo: o OOM pode acontecer mesmo com 80 MiB solicitados.

No **Terminal B**, enquanto a carga roda:

```bash
cat /sys/fs/cgroup/mycontainer/cgroup.procs
cat /sys/fs/cgroup/mycontainer/cpu.stat
cat /sys/fs/cgroup/mycontainer/memory.current
cat /sys/fs/cgroup/mycontainer/memory.events
```

`watch -n 1 cat /sys/fs/cgroup/mycontainer/cpu.stat` atualiza a consulta a cada segundo; finalize o watch com `Ctrl+C`. O teste também pode ser interrompido com `Ctrl+C` no Terminal A.

## 9. Interpretar cpu.stat

Os números são contadores acumulados. Compare o início e o fim de um intervalo em vez de pressupor que começaram em zero.

- `usage_usec`: consumo acumulado de CPU do grupo, em microssegundos.
- `user_usec` e `system_usec`: componentes do tempo de CPU em espaço de usuário e kernel.
- `nr_periods`: períodos de controle contabilizados pelo controlador.
- `nr_throttled`: número de períodos em que houve restrição (*throttling*).
- `throttled_usec`: tempo de throttling contabilizado pelo controlador; não deve ser tratado como medida direta de tempo de espera de uma requisição individual.

Exemplo ilustrativo da prática: `nr_throttled` cresceu de 0 para 258 durante o teste, indicando que o limite foi atingido em períodos de controle. `usage_usec` também aumentou, mostrando consumo de CPU no grupo. Os valores dependem do momento da leitura.

**Atenção à fórmula da aula:** `throttled_usec / (throttled_usec + usage_usec) * 100` calcula uma razão entre contadores, mas não demonstra diretamente a porcentagem de tempo real que a aplicação ficou parada. Concorrência e contabilização do kernel tornam essa interpretação inadequada. Para investigar o impacto real, use deltas dos contadores e métricas de latência e desempenho do workload; não interprete diretamente o número como indisponibilidade.

`awk` é uma linguagem para processar texto: `$1` é o primeiro campo, `$2` o segundo e `END` executa ao final da leitura. Uma consulta simples e sem atribuir significado indevido a uma razão:

```bash
awk '
  $1 == "usage_usec" || $1 == "nr_throttled" ||
  $1 == "throttled_usec" { print $1, $2 }
' /sys/fs/cgroup/mycontainer/cpu.stat
```

## 10. Diagnóstico de problemas frequentes

- **`apt: command not found` no Git Bash:** entre no Ubuntu/WSL e use `apt` no Linux.
- **Contadores quase não mudam após o stress:** confira `cgroup.procs`, `/proc/<PID>/cgroup` e o terminal em que o teste foi iniciado. `echo $$` retorna 1 apenas no Bash inicial do namespace deste laboratório.
- **`Permission denied` ao escrever:** verifique privilégios e delegação; use `sudo tee` no caminho correto. Não altere configurações de grupos de sistema sem compreender o ambiente.
- **`Read-only file system`:** a hierarquia pode estar indisponível para escrita; use um ambiente de teste ou subárvore delegada.
- **`cpu.max` ou `memory.max` ausentes:** confirme cgroup v2 e controladores habilitados na hierarquia pai. Consulte o administrador ou a documentação do gerenciador antes de alterar controles.
- **`No such process`:** identifique novamente o PID externo; processos terminam e PIDs podem ser reutilizados. Confira com `ps` antes de escrever.
- **Teste encerrado por memória:** inspecione `memory.events`, revise o limite e a carga e lembre que os processos compartilham a memória do grupo.

## 11. Encerrar o laboratório

Aguarde o término do `stress` ou interrompa-o com `Ctrl+C` no Terminal A. No Bash isolado:

```bash
exit
```

Encerrar o PID 1 também encerra os processos restantes daquele PID namespace. Antes de remover o cgroup, no Terminal B confirme que não há processos nem cgroups filhos:

```bash
cat /sys/fs/cgroup/mycontainer/cgroup.procs
ls -d /sys/fs/cgroup/mycontainer/*/ 2>/dev/null
```

Se estiver vazio e o grupo tiver sido criado para o laboratório:

```bash
sudo rmdir /sys/fs/cgroup/mycontainer
```

Não remova grupos de sistema ou processos desconhecidos. Se ocorrer erro, investigue os processos, filhos e permissões.

## 12. Exercício e perguntas de revisão

**Exercício complementar:** repita o teste com uma carga de CPU limitada no tempo. Registre `cpu.stat` antes e durante o teste; compare `nr_throttled` e `usage_usec`. Confirme os PIDs e cgroups em cada terminal e encerre o ambiente ao finalizar.

1. Qual a diferença entre programa e processo? O que significam PID e PPID?
2. Por que um Bash pode ser PID 1 dentro do namespace e ter outro PID fora dele?
3. O que `--mount-proc` muda na observação com `ps`?
4. Por que mount namespace não garante, por si só, isolamento de todos os arquivos?
5. Por que os dois workers compartilham o limite configurado em `cpu.max`?
6. Por que o stress pode ter sucesso sem alterar as estatísticas de `mycontainer`?
7. Por que a razão entre `throttled_usec` e `usage_usec` não mede diretamente a espera real da aplicação?
8. O que ocorre com os processos restantes quando o PID 1 do namespace termina?

## 13. Conexão com arquitetura e referências

**Leitura complementar do livro Full Cycle:** capítulo *Introdução à Arquitetura de Software*, seção *Fácil instalação*, páginas impressas 48-49; capítulo *Características*, seção *Automação de infraestrutura*, páginas impressas 254-255. Esses trechos tratam de padronização e automação, não são tutoriais específicos de namespaces ou cgroups. Observação técnica: os containers Linux compartilham o kernel Linux do host efetivo; a imagem não determina um kernel próprio.

**Aplicação profissional:** limites de recursos ajudam a reduzir interferência entre APIs Node ou Go, workers de processamento e serviços de IA, mas precisam ser validados contra carga, latência e memória reais. Em um ambiente compartilhado, o sistema de orquestração pode configurar esses recursos de forma declarativa.

**Fontes técnicas:**

- [Linux Kernel - Control Group v2](https://docs.kernel.org/admin-guide/cgroup-v2.html)
- [Linux manual - unshare(1)](https://man7.org/linux/man-pages/man1/unshare.1.html)
- [Linux manual - pid_namespaces(7)](https://man7.org/linux/man-pages/man7/pid_namespaces.7.html)
- [Linux manual - mount_namespaces(7)](https://man7.org/linux/man-pages/man7/mount_namespaces.7.html)
- [Linux Kernel - CFS Bandwidth Control](https://docs.kernel.org/scheduler/sched-bwc.html)
- [systemd - Control Group Interface](https://wiki.freedesktop.org/Software/systemd/ControlGroupInterface/)

Os exemplos são didáticos. A disponibilidade dos controladores e os caminhos de cgroups podem variar; adapte o laboratório ao ambiente em uso.
