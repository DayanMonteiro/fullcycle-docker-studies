# 04 | Explorando imagens Docker

Full Cycle 4.0 • Docker na prática • 02.01.04

Guia de estudo em português, com comandos para Windows PowerShell e Linux Bash. Base: resumo oficial fornecido pelo estudante, organizado em cinco seções. Notas de mentoria e correções são explicitamente identificadas. Os exemplos são independentes, salvo indicação em contrário.

## 1. Entendendo imagens Docker

Base oficial: uma imagem é um pacote imutável de código, bibliotecas, dependências, ferramentas e configurações. Funciona como modelo para criar containers. Camadas compartilhadas economizam espaço e evitam downloads repetidos. Imagens oficiais, como nginx, redis e mysql, normalmente aparecem sem namespace explícito; imagens de terceiros usam nomes como usuario/imagem-personalizada.

Nota de mentoria: um container pode estar em execução ou parado. A imagem contém filesystem e metadados, mas depende do runtime e do kernel. Nem toda instrução Dockerfile cria uma camada de filesystem: RUN, COPY e ADD normalmente criam alterações; CMD e ENTRYPOINT configuram metadados.

Modelo: imagem (camadas somente leitura) → container A / container B (camadas graváveis independentes). Camadas comuns são reutilizadas pelo armazenamento local. Tags são referências mutáveis, não modificações da imagem.

## 2. Gerenciamento de imagens

Base oficial: listar, remover e inspecionar imagens. A listagem tradicional mostra REPOSITORY, TAG, IMAGE ID, CREATED e SIZE. Em versões recentes, o formato pode mostrar IMAGE, ID, DISK USAGE, CONTENT SIZE e EXTRA, como observado no ambiente de estudo.

**Windows PowerShell**

```powershell
docker images
docker image ls
docker images -a
docker images -q
```

**Linux Bash**

```bash
docker images
docker image ls
docker images -a
docker images -q
```

DISK USAGE representa o espaço atribuído à imagem no armazenamento local; CONTENT SIZE representa o tamanho do conteúdo da imagem, geralmente compactado. Camadas compartilhadas impedem somar os valores como se fossem espaço exclusivo. U indica imagem em uso.

### Remoção e inspeção

**Windows PowerShell**

```powershell
docker rmi nginx
docker inspect nginx
docker image inspect nginx
```

**Linux Bash**

```bash
docker rmi nginx
docker inspect nginx
docker image inspect nginx
```

A remoção pode falhar se houver containers associados, inclusive parados. Verifique antes com docker ps -a; remova apenas containers descartáveis. docker image inspect é mais explícito que docker inspect e evita ambiguidades. O JSON inclui ID, tags, camadas, variáveis de ambiente, Entrypoint e volumes declarados.

**Windows PowerShell**

```powershell
docker inspect --format='{{.Id}}' nginx
docker image inspect --format='{{.Id}}' nginx
docker image inspect --format='{{.Os}}' nginx
docker image inspect --format='{{.Architecture}}' nginx
docker image inspect --format='{{json .RootFS.Layers}}' nginx
```

**Linux Bash**

```bash
docker inspect --format='{{.Id}}' nginx
docker image inspect --format='{{.Id}}' nginx
docker image inspect --format='{{.Os}}' nginx
docker image inspect --format='{{.Architecture}}' nginx
docker image inspect --format='{{json .RootFS.Layers}}' nginx
```

Complemento: --format usa Go Templates. .Id seleciona um campo; json serializa o valor. O erro unknown flag: --format observado na aula ocorreu ao digitar inspet em vez de inspect. A correção é igual nos dois sistemas.

## 3. Trabalhando com registries

Base oficial: registries armazenam e distribuem imagens. Docker Hub é o registry padrão; outros exemplos são Amazon ECR, Google GCR, Azure ACR e registries privados. Nota de atualização: para novos projetos Google Cloud, considere Artifact Registry, sucessor do GCR.

**Windows PowerShell**

```powershell
docker search ubuntu
docker pull nginx
docker pull nginx:1.21
docker run nginx
docker run redis
```

**Linux Bash**

```bash
docker search ubuntu
docker pull nginx
docker pull nginx:1.21
docker run nginx
docker run redis
```

A tag 1.21 é exemplo histórico do resumo, não recomendação de produção. docker pull apenas obtém a imagem; docker run cria e inicia um container e, por padrão, baixa a imagem se ausente. Sem -d, o terminal fica conectado à execução. Não é necessário criar uma pasta nova para esses comandos. O diretório importa para build context, Compose e caminhos locais, não para a listagem ou pull.

**Windows PowerShell**

```powershell
docker run -d --name redis-study redis
docker ps
docker stop redis-study
docker rm redis-study
```

**Linux Bash**

```bash
docker run -d --name redis-study redis
docker ps
docker stop redis-study
docker rm redis-study
```

Exemplo complementar independente: nomeie o container para facilitar a limpeza. Execute somente se o nome estiver disponível. Não publica portas no host.

## 4. Comandos úteis e espaço em disco

Base oficial: image prune remove imagens dangling elegíveis; -a amplia para imagens sem referência de containers. Revise os recursos antes de remover.

**Windows PowerShell**

```powershell
docker images --filter "dangling=true"
docker images --filter "reference=nginx:*"
docker images --filter "before=nginx:1.19"
docker images --filter "since=nginx"
docker system df
docker system df -v
```

**Linux Bash**

```bash
docker images --filter "dangling=true"
docker images --filter "reference=nginx:*"
docker images --filter "before=nginx:1.19"
docker images --filter "since=nginx"
docker system df
docker system df -v
```

before e since comparam a data de criação com uma imagem de referência existente localmente, não com uma data literal. O detalhamento mostra tamanho compartilhado, exclusivo e containers associados. Espaço recuperável é uma estimativa, não garantia de espaço liberado no disco físico.

**Windows PowerShell**

```powershell
docker image prune
docker image prune -a
```

**Linux Bash**

```bash
docker image prune
docker image prune -a
```

Remoção múltipla: substitua os nomes pelos de imagens descartáveis. O comando em lote tenta remover todas as imagens listadas; pode falhar por referências, tags múltiplas ou containers associados. Não use -f indiscriminadamente.

**Windows PowerShell**

```powershell
docker rmi image1 image2 image3
```

**Linux Bash**

```bash
docker rmi image1 image2 image3
```

**Windows PowerShell**

```powershell
$ids = @(docker images -q | Sort-Object -Unique)
if ($ids.Count -gt 0) { docker rmi $ids }
```

**Linux Bash**

```bash
docker rmi $(docker images -q)
```

O exemplo Bash reproduz o resumo oficial; se a lista estiver vazia, o comando retorna erro de argumentos. Alternativa Bash com proteção contra lista vazia:

**Windows PowerShell**

```powershell
$ids = @(docker images -q | Sort-Object -Unique)
if ($ids.Count -gt 0) { docker rmi $ids }
```

**Linux Bash**

```bash
mapfile -t ids < <(docker images -q | sort -u)
if ((${#ids[@]})); then docker rmi "${ids[@]}"; fi
```

### Limpeza geral: correção do resumo oficial

**Windows PowerShell**

```powershell
docker system prune
```

**Linux Bash**

```bash
docker system prune
```

Por padrão, system prune remove containers parados, redes não utilizadas, imagens dangling e cache de build não utilizado. Não remove volumes por padrão, ao contrário da descrição do resumo. --volumes inclui volumes anônimos não utilizados; -a amplia a remoção de imagens. Dados podem ser perdidos ao remover containers ou volumes. Confira docker system df e docker ps -a antes de confirmar.

## 5. Docker Hub

Base oficial: uma conta possui namespace, usado em referências como joaosilva/nome-da-imagem. Repositórios públicos permitem acesso público; privados exigem autenticação e autorização. Tags organizam versões e variantes. Integrações de build com GitHub ou Bitbucket, webhooks, histórico de builds e gerenciamento de tags apoiam CI/CD; disponibilidade depende do plano e configuração.

Imagens oficiais (Docker Official Images), Verified Publisher e imagens da comunidade têm diferentes modelos de manutenção e identificação. Complemento: Docker Sponsored OSS é outro programa de apoio a projetos open source. Selos não garantem ausência de vulnerabilidades nem suporte universal. Avalie mantenedor, origem, atualização e documentação.

### Tags, IDs e digests — complemento

latest é apenas a tag padrão quando nenhuma é indicada, não garantia de versão mais nova. Tags específicas também podem mudar. ID identifica a configuração da imagem local; digest identifica conteúdo de manifesto ou índice no registry. Para maior reprodutibilidade, fixe um digest real e mantenha uma política de atualização.

**Windows PowerShell**

```powershell
docker image inspect --format='{{json .RepoTags}}' nginx
docker image inspect --format='{{json .RepoDigests}}' nginx
docker image tag nginx:latest nginx:study
```

**Linux Bash**

```bash
docker image inspect --format='{{json .RepoTags}}' nginx
docker image inspect --format='{{json .RepoDigests}}' nginx
docker image tag nginx:latest nginx:study
```

O comando tag cria outra referência para a mesma imagem, sem duplicar suas camadas. Para pull por digest, substitua DIGEST pelo hash SHA-256 real obtido do registry.

**Windows PowerShell**

```powershell
docker pull nginx@sha256:DIGEST
```

**Linux Bash**

```bash
docker pull nginx@sha256:DIGEST
```

### SBOM e Docker Scout — complemento

SBOM (Software Bill of Materials) é um inventário de componentes, versões e dependências. Vai além de package-lock.json, podendo incluir pacotes do sistema operacional. CVE identifica vulnerabilidades conhecidas; severidade e contexto de exploração ajudam a priorizar correções. SBOM não é uma garantia de segurança.

**Windows PowerShell**

```powershell
docker scout version
docker scout quickview nginx:latest
docker scout cves nginx:latest
docker scout sbom nginx:latest
docker scout recommendations nginx:latest
```

**Linux Bash**

```bash
docker scout version
docker scout quickview nginx:latest
docker scout cves nginx:latest
docker scout sbom nginx:latest
docker scout recommendations nginx:latest
```

Scout requer CLI/plugin disponível e pode exigir autenticação ou acesso à rede. Os resultados dependem da imagem e das bases de vulnerabilidades. Os comandos acima são complementos de mentoria; o resumo oficial enviado não detalha a aula de Scout. Não foram executados neste ambiente.

Aplicação profissional: em CI/CD, construir imagem, gerar SBOM, analisar CVEs, avaliar severidade e exposição, corrigir dependências, publicar imagem e implantar referência controlada. Para React/Next.js, Go e Python, escolha bases mantidas, reduza dependências desnecessárias e revise atualizações regularmente.

## 6. Revisão e referências

Checklist de revisão: explicar imagem versus container; diferenciar tag, ID e digest; interpretar camadas e espaço compartilhado; inspecionar metadados; distinguir pull de run; selecionar imagens confiáveis; interpretar SBOM e CVEs; planejar limpeza sem perder dados.

Fonte principal: resumo oficial do capítulo fornecido pelo estudante. Referências complementares para consulta (não verificadas online nesta elaboração):

https://docs.docker.com/reference/cli/docker/image/

https://docs.docker.com/reference/cli/docker/system/prune/

https://docs.docker.com/reference/cli/docker/image/inspect/

https://docs.docker.com/docker-hub/

https://docs.docker.com/scout/

https://docs.docker.com/reference/cli/docker/scout/
