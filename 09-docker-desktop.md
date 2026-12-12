# 09 — Docker Desktop

> Full Cycle 4.0 · Docker na prática · 12/12/2026
>
> Material complementar do mentor, baseado nos tópicos das aulas e nas discussões de estudo. Não é um resumo oficial da Full Cycle.

## 1. Visão geral

O Docker Desktop integra uma interface gráfica, ferramentas de linha de comando e um ambiente para executar containers. No nosso ambiente Windows 11, o Docker Engine utiliza o backend Linux do WSL2. O desenvolvimento continua no VS Code com Git Bash ou PowerShell, sem exigir o uso do terminal Ubuntu.

```mermaid
flowchart TD
    subgraph Host[Windows 11]
        A[VS Code / Git Bash / PowerShell]
        B[Docker Desktop GUI]
        A --> C[Docker CLI]
        subgraph Backend[WSL2 - Linux backend]
            D[Docker Engine]
            D --> E[Containers]
            D --> F[Images]
            D --> G[Volumes]
            D --> H[Networks]
        end
        C --> D
        B --> D
    end
    classDef host fill:#dbeafe,stroke:#2563eb,color:#172554
    classDef engine fill:#ede9fe,stroke:#7c3aed,color:#2e1065
    classDef resource fill:#dcfce7,stroke:#16a34a,color:#14532d
    class A,B,C host
    class D engine
    class E,F,G,H resource
```

A interface gráfica facilita inspeções e diagnósticos locais. A CLI continua sendo essencial para automação, servidores e CI/CD. Ambas podem operar sobre o mesmo Engine quando utilizam o mesmo contexto.

## 2. Referência rápida: interface e CLI

| Área | Comandos de consulta |
| --- | --- |
| Containers | `docker ps -a`, `docker logs <container>`, `docker stats` |
| Images | `docker images`, `docker image inspect <image>`, `docker history <image>` |
| Volumes | `docker volume ls`, `docker volume inspect <volume>` |
| Builds | `docker buildx ls`, `docker buildx history ls`, `docker buildx du` |
| Docker Scout | `docker scout quickview <image>`, `docker scout cves <image>` |
| Extensions | `docker extension ls` |
| Diagnóstico | `docker info`, `docker context ls`, `docker system df -v` |

Os fundamentos dessas operações já estão documentados nos módulos 02 a 08. Os comandos acima são referências, não exercícios validados. Substitua os parâmetros entre `< >` pelos nomes reais.

## 3. Extensões

Durante a aula, encontramos uma diferença entre a interface do professor e a instalação local. A possível causa da indisponibilidade do marketplace era a desativação das extensões.

Procedimento orientado:

1. Abrir **Settings → Extensions**.
2. Habilitar **Enable Docker Extensions**.
3. Clicar em **Apply** (ou equivalente na versão instalada).
4. Abrir **Extensions** no menu lateral e acessar o catálogo disponível.

A instalação de uma extensão não foi confirmada. Os nomes e a disponibilidade das opções podem variar conforme a versão e as políticas administrativas.

```bash
# Display the available extension management commands.
docker extension --help

# List extensions currently installed in Docker Desktop.
docker extension ls
```

Extensões de terceiros podem acessar o Docker Engine e, dependendo da implementação, recursos do host. Avalie a procedência, permissões, manutenção e necessidade antes de instalar. A presença no marketplace não garante segurança absoluta.

## 4. Configurações avançadas

| Configuração | Finalidade |
| --- | --- |
| General | Comportamento geral do Docker Desktop |
| Resources / Resource Saver | Gerenciamento de recursos e redução de consumo durante inatividade |
| WSL Integration | Integração com distribuições WSL2 |
| Docker Engine | Configuração do daemon |
| Network / Proxies | Conectividade e acesso à rede |
| Builders | Gerenciamento das instâncias de build |
| Kubernetes | Ambiente local de orquestração, quando necessário |
| Troubleshoot | Diagnóstico e recuperação do ambiente |

No notebook pessoal (Ryzen 7 7730U, 32 GB de RAM e SSD de 1 TB), os limites de CPU e memória do backend WSL2 podem ser definidos no arquivo `%USERPROFILE%\\.wslconfig`. Esses limites afetam o WSL2 como um todo. Não há necessidade de alterá-los sem observar o consumo real. Nenhuma alteração foi confirmada durante o módulo.

```bash
# Inspect Docker Engine and resource information.
docker info

# Monitor live container resource usage.
docker stats

# Inspect detailed Docker storage usage.
docker system df -v
```

No PowerShell:

```powershell
# List WSL distributions and their versions.
wsl -l -v

# Read the WSL configuration only if it exists.
if (Test-Path "$env:USERPROFILE\.wslconfig") {
    Get-Content "$env:USERPROFILE\.wslconfig"
}
```

**Cuidados:** não excluir volumes apenas porque estão sem uso; não executar uma redefinição de fábrica sem avaliar os dados locais e realizar backups; não habilitar Kubernetes ou instalar extensões sem necessidade.

## 5. Registro de estudo

- Aulas assistidas: 7/7 (57min07s).
- Objetivos específicos confirmados: nenhum.
- Exercícios práticos validados: nenhum.
- Domínio teórico e prático: não avaliado.
- Numeração 09: segue a sequência da plataforma utilizada nos estudos; a grade PDF registra Docker Desktop como módulo 08.

## 6. Referências oficiais para consulta

- [Docker Desktop](https://docs.docker.com/desktop/)
- [Docker Desktop settings](https://docs.docker.com/desktop/settings-and-maintenance/settings/)
- [Docker Extensions](https://docs.docker.com/extensions/)
- [Docker Scout](https://docs.docker.com/scout/)
- [Docker CLI reference](https://docs.docker.com/reference/cli/docker/)
- [Microsoft — Advanced settings configuration in WSL](https://learn.microsoft.com/en-us/windows/wsl/wsl-config)
