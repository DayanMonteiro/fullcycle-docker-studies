# 01 — Kickoff | Docker for Development

> Full Cycle 4.0 · Docker e Containers · 02.02.02 — Pontapé inicial
>
> Conclusão dos conteúdos identificados: 14/12/2026.

## 1. Visão geral

Este módulo introduz o uso do Docker como ambiente de desenvolvimento, com foco em padronização, reprodutibilidade e produtividade. Estas são anotações autorais de estudo, complementadas por orientações técnicas do mentor.

## 2. Projeto oficial do curso

O projeto envolve:

- Criação de um projeto Node.js.
- Criação de um Dockerfile.
- Criação do Docker Compose para desenvolvimento.
- Utilização do projeto no VS Code com Dev Containers e outras IDEs.

## 3. Docker Desktop vs. Docker Engine

Complemento técnico:

| Característica               | Docker Desktop                 | Docker Engine no Linux |
| ---------------------------- | ------------------------------ | ---------------------- |
| Interface gráfica            | Integrada                      | Não integrada          |
| CLI Docker                   | Disponível                     | Disponível             |
| Compose                      | Integrado                      | Plugin instalável      |
| Execução de containers Linux | Backend Linux no Windows/macOS | Nativa                 |
| Uso recomendado neste estudo | Windows 11                     | Ubuntu nativo          |

Docker Desktop oferece uma experiência integrada; Docker Engine fornece o mecanismo de execução e gerenciamento de containers. No Windows, o Docker Desktop pode utilizar WSL 2 como backend Linux.

```mermaid
flowchart TD
    A[Windows 11] --> B[PowerShell / Git Bash]
    A --> C[Ubuntu WSL 2]
    B --> D[Docker CLI]
    C --> E[Docker CLI Linux]
    D --> F[Docker Desktop - WSL 2 backend]
    E --> F
    F --> G[Docker Engine]
    G --> H[Containers]
    G --> I[Images]
    G --> J[Volumes and networks]
```

### Comandos no Windows (PowerShell)

```powershell
# List installed distributions and their WSL architecture.
wsl -l -v
# Display WSL software and Linux kernel versions.
wsl --version
# Check the default distribution and WSL architecture.
wsl --status
# Open the Ubuntu distribution.
wsl -d Ubuntu
```

### Comandos dentro do Ubuntu (Bash)

```bash
# Check the Docker client version.
docker --version
# Verify client-to-server communication.
docker version
# Check Docker Compose availability.
docker compose version
# List running containers.
docker ps
```

## 4. Otimização do ambiente (complemento do mentor)

Ao desenvolver pelo WSL, projetos armazenados no sistema de arquivos Linux (`~/projects/`) geralmente apresentam melhor desempenho em operações intensivas de arquivos do que projetos em `/mnt/c/`, especialmente com bind mounts, `node_modules` e hot reload.

Git Bash não equivale a um terminal Linux nativo: utiliza ferramentas compatíveis com Unix sobre Windows e pode converter automaticamente caminhos passados ao Docker.

Ajustes de CPU, RAM e swap podem ser realizados via `.wslconfig` no Windows, conforme a carga real de trabalho. Resource Saver e monitoramento de containers também ajudam a controlar recursos. Nenhuma migração de projeto ou alteração de limites foi confirmada neste módulo.

```bash
# Monitor running containers and resource consumption.
docker stats
```

## 5. Imagens de desenvolvimento vs. produção (complemento do mentor)

| Aspecto            | Desenvolvimento                          | Produção                                      |
| ------------------ | ---------------------------------------- | --------------------------------------------- |
| Objetivo           | Developer Experience (DX)                | Execução confiável e segura                   |
| Dependências       | Runtime e ferramentas de desenvolvimento | Necessárias à execução                        |
| Código             | Frequentemente montado via bind mount    | Geralmente incorporado à imagem               |
| Hot reload / debug | Úteis                                    | Geralmente desabilitados                      |
| Tamanho            | Equilíbrio com produtividade             | Otimizado                                     |
| Segurança          | Necessária                               | Necessária, com superfície de ataque reduzida |

A padronização das versões do Node.js, ferramentas e dependências reduz divergências entre máquinas e facilita o onboarding. Esses conceitos também se aplicam a React, Next.js, Go e Python.

## 6. Introdução a Dev Containers (complemento do mentor)

A extensão oficial **Dev Containers**, da Microsoft, permite usar um container como ambiente de desenvolvimento. A interface do VS Code permanece no host, enquanto o VS Code Server e as ferramentas configuradas executam no container.

```mermaid
flowchart LR
    A[VS Code UI - Host] --> B[Dev Containers extension]
    B --> C[Development container]
    subgraph D[Container environment]
        C --> E[VS Code Server]
        C --> F[Node.js and npm]
        C --> G[Development tools]
        C --> H[Project workspace]
    end
```

Instalação sugerida (PowerShell, Git Bash ou Bash com CLI do VS Code disponível):

```bash
# Install the official Microsoft Dev Containers extension.
code --install-extension ms-vscode-remote.remote-containers
# List installed extensions to verify installation.
code --list-extensions
```

Estrutura ilustrativa, não a estrutura oficial confirmada do projeto:

```text
node-project/
├── .devcontainer/
│   └── devcontainer.json
├── src/
├── Dockerfile
├── compose.yaml
├── .dockerignore
├── package.json
└── package-lock.json
```

O `devcontainer.json` descreve a configuração do ambiente, podendo definir extensões, usuário, portas e comandos de inicialização. A instalação da extensão e a criação do Dev Container ainda não foram confirmadas.

## 8. Próximos passos

Prosseguir para o módulo Dockerfile para desenvolvimento, seguindo a sequência oficial. Não duplicar a documentação de fundamentos do curso anterior. Avaliar posteriormente os conhecimentos teóricos e a implementação do ambiente de desenvolvimento.

## Referências

- Full Cycle 4.0 — grade curricular, módulo 02.02.02, e slide de apresentação do projeto (materiais de estudo).
- [Docker Desktop e WSL 2](https://docs.docker.com/desktop/features/wsl/)
- [Microsoft — comandos básicos do WSL](https://learn.microsoft.com/windows/wsl/basic-commands)
- [VS Code — Dev Containers](https://code.visualstudio.com/docs/devcontainers/containers)
- [Docker Engine](https://docs.docker.com/engine/)

---

Anotações de estudo autorais. Os complementos técnicos não representam transcrição das aulas oficiais.
