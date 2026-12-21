# 04 - Sistemas de arquivos e revisão do curso

**Full Cycle 4.0 · Containers Deep Dive · Módulo final**

Guia para consulta sobre sistemas de arquivos especiais em containers e revisão das camadas estudadas. Os exemplos são didáticos; montagens, permissões e caminhos efetivos variam conforme o sistema e a configuração.

## 1. Filesystem e montagens

Um sistema de arquivos organiza dados e fornece uma interface para acessá-los. Uma **montagem** conecta um sistema de arquivos a um caminho, como `/proc`. Em containers Linux, o **mount namespace** fornece uma visão específica das montagens; não garante, sozinho, isolamento completo dos arquivos ou segurança.

```mermaid
flowchart LR
    A["Processo do container"] --> B["Visão de montagens"]
    B --> C["rootfs e arquivos"]
    B --> D["procfs e sysfs"]
    B --> E["tmpfs e outros mounts"]
```

O root filesystem fornece a árvore inicial de arquivos. A imagem pode contribuir com camadas de leitura e o container com uma camada gravável; volumes, bind mounts e montagens especiais podem ser adicionados. Uma montagem sobre um diretório esconde os arquivos anteriores naquele caminho enquanto estiver ativa.

| Sistema | Propósito | Caminho comum, não obrigatório |
| --- | --- | --- |
| tmpfs | Arquivos temporários | `/dev/shm`, `/run`, outros |
| procfs | Interface de processos e kernel | `/proc` |
| sysfs | Objetos, dispositivos e atributos do kernel | `/sys` |
| mqueue | Interface para filas POSIX | `/dev/mqueue` |
| debugfs | Depuração do kernel | `/sys/kernel/debug` |
| cgroupfs | Interface de controle de recursos | `/sys/fs/cgroup` |

## 2. tmpfs - dados temporários

O tmpfs guarda arquivos em **memória virtual**. Dependendo da configuração, páginas podem ir para swap; portanto, não se deve garantir que nunca atinjam o disco. O conteúdo não é persistido pelo próprio tmpfs após sua desmontagem. No Docker, uma montagem tmpfs é removida quando o container para; dados que precisam persistir exigem outra estratégia.

É útil para arquivos temporários e testes isolados. O consumo pode contar para o limite de memória do container e contribuir para OOM. Uma montagem tmpfs não é, por si só, um cofre de segredos.

Exemplo opcional em ambiente Docker Linux, incluindo uma VM Linux do Docker Desktop quando suportado:

```bash
docker run --rm --mount type=tmpfs,destination=/scratch alpine sh -c 'echo example > /scratch/demo && cat /scratch/demo'
```

O comando cria, lê e remove um container temporário; a imagem pode ser baixada. Ao fim, a montagem desaparece. Compare com volume nomeado e bind mount: eles têm ciclos de vida diferentes e podem persistir. Os diretórios `/tmp`, `/run` e `/dev` não são automaticamente tmpfs em todas as configurações.

## 3. procfs - processos e kernel

O procfs é um sistema de arquivos virtual geralmente montado em `/proc`. Ele expõe informações geradas pelo kernel e, em alguns arquivos, interfaces configuráveis. A visibilidade depende de namespaces e permissões; arquivos de CPU e memória podem refletir informações do host efetivo e não necessariamente os limites do container.

```bash
cat /proc/self/status
cat /proc/self/cgroup
cat /proc/mounts
```

`/proc/self` refere-se ao processo que acessa o caminho; por isso, ao usar `cat`, ele se refere ao próprio `cat`, não necessariamente ao shell. `/proc/mounts` mostra a visão de montagens do processo. Evite alterar arquivos do kernel durante a inspeção.

Na prática com `unshare --pid --fork --mount-proc`, montamos `/proc` para o novo PID namespace. O `ps` pôde, então, mostrar a visão de processos correspondente: o mesmo Bash era PID 1 dentro do namespace e tinha outro PID na visão externa.

```mermaid
flowchart LR
    A["PID namespace"] --> B["Procfs apropriado"]
    B --> C["ps lê os processos visíveis"]
```

## 4. sysfs - objetos e dispositivos

O sysfs normalmente está em `/sys` e expõe uma estrutura de objetos do kernel, dispositivos, drivers e atributos. Exemplos: `/sys/class`, `/sys/devices` e `/sys/block`. Algumas interfaces permitem escrita, mas isso depende de permissões e políticas; em containers podem estar restritas ou montadas somente para leitura.

```bash
ls /sys/class
ls /sys/block
```

Não presuma que a visão seja uma lista completa e isolada dos dispositivos do container. Procfs e sysfs são interfaces distintas e complementares: uma não precisa da outra para existir.

## 5. mqueue - comunicação entre processos

O mqueue expõe filas de mensagens **POSIX** para **IPC** - comunicação entre processos. Quando montado, o caminho comum é `/dev/mqueue`. Filas POSIX são mecanismos locais do sistema operacional e não equivalem a um broker distribuído como RabbitMQ ou Kafka. Sua disponibilidade e visibilidade dependem da montagem, do IPC namespace e das permissões.

```bash
ls -ld /dev/mqueue
```

Se o caminho não existir ou estiver inacessível, isso não prova falha do container: a montagem pode não ter sido configurada. O mqueue não exige que procfs ou tmpfs estejam montados como dependências diretas.

## 6. debugfs - depuração do kernel

O debugfs disponibiliza interfaces de depuração do kernel, frequentemente montadas em `/sys/kernel/debug`. Seu conteúdo depende do kernel e da configuração; não é uma API estável para aplicações comuns. Pode estar ausente, não montado ou inacessível em containers.

Os recursos de tracing podem usar **tracefs**, frequentemente montado em `/sys/kernel/tracing`; algumas configurações ainda expõem uma localização de compatibilidade sob debugfs. Não monte debugfs nem conceda privilégios adicionais em ambientes compartilhados apenas para reproduzir um exemplo.

## 7. cgroupfs e controle de recursos

A interface de cgroups costuma aparecer em `/sys/fs/cgroup`. Em cgroups v2, arquivos como `cpu.max`, `memory.max`, `cgroup.procs` e `cpu.stat` permitem consultar ou configurar controles, quando disponíveis e autorizados. Limites são hierárquicos e podem existir em grupos ancestrais.

```bash
cat /proc/self/cgroup
stat -fc %T /sys/fs/cgroup
```

`cgroup2fs` indica montagem cgroup v2. Na prática, associamos um Bash a um grupo, definimos quota de CPU e limite de memória e vimos `nr_throttled` aumentar sob carga. A razão entre `throttled_usec` e `usage_usec` não mede diretamente a porcentagem do tempo real de espera da aplicação.

## 8. Inspeção prática sem alterar configurações

No Linux, `findmnt` pode exibir o tipo e as opções de uma montagem quando disponível:

```bash
findmnt -T /proc
findmnt -T /sys
findmnt -T /dev/shm
```

Para um container existente e em execução, caso tenha `cat` instalado:

```bash
docker exec nome-do-container cat /proc/mounts
```

Use o nome real do container. Esses comandos consultam o ambiente; não demonstram automaticamente isolamento completo. Evite imprimir dados sensíveis ao compartilhar saídas.

## 9. Resumo do curso Containers Deep Dive

**Módulo 1 - fundamentos:** containers Linux executam processos em ambientes isolados que compartilham o kernel Linux do host efetivo; VMs normalmente possuem kernel convidado. Namespaces fornecem visões de recursos e cgroups controlam e contabilizam recursos.

**Módulo 2 - runtimes:** LXC/LXD, Docker, CRI-O, Podman e o histórico rkt ocupam papéis distintos. LXD pode gerenciar containers de sistema; Docker e Podman são ferramentas mais abrangentes, com modelos arquiteturais diferentes. Rkt é um projeto encerrado.

**Módulo 3 - OCI, containerd e runc:** a OCI define especificações para imagem, distribuição e runtime. Containerd gerencia imagens e ciclo de vida; um runtime OCI, como runc, prepara e executa processos. Implementações e integrações podem variar.

**Módulo 4 - sistemas de arquivos:** montagens e interfaces como tmpfs, procfs, sysfs, mqueue, debugfs e cgroupfs dão acesso a arquivos e recursos do kernel conforme configuração e permissões.

```mermaid
flowchart LR
    A["OCI: padrões"] --> B["Engine e containerd"]
    B --> C["Runtime OCI: runc"]
    C --> D["Processo isolado"]
    D --> E["Kernel Linux"]
```

O diagrama é um modelo conceitual: OCI define especificações, não é uma etapa de execução. O Docker CLI normalmente conversa com dockerd; o containerd pode usar um shim e um runtime OCI. Nem toda stack usa exatamente esses componentes.

## 10. Perguntas e exercício de revisão

1. Por que uma montagem tmpfs não é uma opção para persistir dados entre paradas de um container Docker?
2. Por que tmpfs não garante que dados nunca alcancem o disco?
3. O que `/proc/self` representa quando acessado por um processo?
4. Qual foi a função de `--mount-proc` na prática de PID namespace?
5. Por que `sysfs` e `debugfs` podem estar restritos em containers?
6. Qual a diferença entre uma fila POSIX local e um broker distribuído?
7. Que problema OCI, containerd e runc resolvem em camadas diferentes?

**Exercício complementar:** em ambiente de teste, consulte `/proc/mounts` e identifique o tipo e as opções das montagens em `/proc` e `/sys`. Se Docker estiver disponível, execute o exemplo de tmpfs e explique o que ocorre quando o container para. Compare os resultados com as expectativas sem modificar as montagens do host.

## 11. Leitura complementar e referências

**Livro Full Cycle:** capítulo Introdução à Arquitetura de Software, seção “Fácil instalação”, páginas impressas 48-49; capítulo Características, seção “Automação de infraestrutura”, páginas 254-255. A relação com containers é conceitual: padronização e automação de ambientes. O livro não substitui a documentação do kernel sobre filesystems. Os containers Linux compartilham o kernel Linux do host efetivo, não o kernel de uma imagem.

**Referências oficiais e técnicas fornecidas no curso:**

- [runc - OpenContainers](https://github.com/opencontainers/runc)
- [Docker Documentation](https://docs.docker.com/)
- [containerd Documentation](https://containerd.io/docs/)
- [Linux manual - tmpfs](https://man7.org/linux/man-pages/man5/tmpfs.5.html)
- [Linux Kernel - procfs](https://docs.kernel.org/filesystems/proc.html)
- [Linux Kernel - sysfs](https://docs.kernel.org/filesystems/sysfs.html)
- [Linux manual - cgroups](https://man7.org/linux/man-pages/man7/cgroups.7.html)
- [Linux manual - POSIX message queues](https://man7.org/linux/man-pages/man7/mq_overview.7.html)
- [Linux Kernel - debugfs](https://docs.kernel.org/filesystems/debugfs.html)
- [Linux Kernel - cgroups v2](https://docs.kernel.org/admin-guide/cgroup-v2.html)
- [Linux manual - namespaces](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- [Open Container Initiative](https://opencontainers.org/)
- [LXC](https://linuxcontainers.org/)
- [Kubernetes](https://kubernetes.io/)
- [CRI-O](https://cri-o.io/)
- [Podman](https://podman.io/)
- [CNCF](https://www.cncf.io/)

As práticas de inspeção e o exercício são complementares; sua execução não é presumida. A finalização das aulas não comprova domínio sem avaliação adicional.
