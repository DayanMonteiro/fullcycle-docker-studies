# Sistema de build do Docker

**Guia de estudos | Docker para Produção**

Este material reúne os temas, os slides e as práticas compartilhados para o módulo. Os exemplos são genéricos. Quando a grade informou apenas o título de uma aula, sem seu conteúdo, o texto apresenta uma introdução complementar, sem atribuí-la ao professor.

## Conteúdo do módulo

1. Legacy builder
2. BuildKit
3. Habilitando BuildKit
4. O que são builders
5. Builder na prática
6. Builds multiplataforma
7. Build com Windows
8. Tutorial: suporte a Windows Containers
9. Inspecionando manifestos de imagens
10. Criando manifestos multiplataforma personalizados
11. Modelos de distribuições de imagens multiplataforma

## 1. Imagens, Dockerfile e build

Uma imagem de container reúne configuração e camadas de sistema de arquivos. O Dockerfile descreve como construí-la: `FROM` seleciona uma base, `RUN` executa uma operação durante o build, `COPY` adiciona arquivos e `CMD` define um comando padrão para a execução.

```dockerfile
FROM node:24.3.0-slim
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
CMD ["node", "index.js"]
```

O exemplo pressupõe uma aplicação com `package.json`, arquivo de lock e `index.js`. Copiar os arquivos de dependências antes do restante do código pode permitir que o cache da instalação seja reutilizado quando apenas o código muda. A escolha da versão de base deve considerar compatibilidade e manutenção.

```bash
docker build -t meu-app:1.0 .
```

O ponto indica o **contexto de build**, conjunto de arquivos disponibilizado ao builder. Um `.dockerignore` reduz o contexto e evita enviar arquivos desnecessários, como dependências locais e artefatos de build. Não inclua segredos no contexto nem os copie para camadas.

## 2. Legacy builder

O builder tradicional do Docker processa instruções de maneira predominantemente sequencial. No modelo apresentado na aula, operações de build criam resultados intermediários que dão origem às camadas da imagem final. A reutilização de cache depende das entradas e da sequência das instruções: uma alteração pode exigir a reconstrução das etapas posteriores.

Esse modelo histórico tem limitações em processamento paralelo e flexibilidade de cache, que motivam a adoção do BuildKit. Nem toda instrução cria uma camada de sistema de arquivos: `CMD`, por exemplo, altera configuração da imagem.

## 3. BuildKit e LLB

BuildKit é o mecanismo de construção que organiza operações de build como um grafo de dependências. Isso permite executar etapas independentes em paralelo, aproveitar cache de forma mais granular e exportar resultados para destinos diferentes.

O **LLB** (Low-Level Build) é a representação de baixo nível usada pelo BuildKit para descrever operações e suas dependências. Um frontend, como o de Dockerfile, converte a definição de entrada nessa representação. Consulte [BuildKit: Exploring LLB](https://github.com/moby/buildkit#exploring-llb).

Benefícios úteis em produção incluem builds em múltiplas etapas, controle de cache, construção multiplataforma e mecanismos próprios para fornecer segredos ao build. O desempenho depende das etapas, dos recursos disponíveis e do cache; paralelismo não torna necessariamente todo build mais rápido.

## 4. Habilitação e diagnóstico

BuildKit é integrado aos fluxos modernos do Docker, mas o comportamento depende da instalação e da configuração. Para investigar o ambiente:

```bash
docker version
docker buildx version
docker buildx ls
```

Em ambientes que respeitam a variável de ambiente, uma execução pode solicitar BuildKit assim:

```bash
DOCKER_BUILDKIT=1 docker build -t meu-app:1.0 .
```

Este exemplo usa sintaxe Bash. A disponibilidade de opções depende do Docker Engine, Buildx e driver instalados. A grade menciona uma aula sobre habilitação, mas não foram fornecidos seus detalhes; os comandos acima são um complemento para diagnóstico.

## 5. Builders e drivers

Um **builder** é uma instância usada pelo Buildx para encaminhar builds ao backend BuildKit. O driver determina onde e como esse backend funciona.

| Driver ou serviço | Uso geral |
|---|---|
| `docker` | Builder integrado ao Docker Engine. |
| `docker-container` | Executa BuildKit em um container gerenciado pelo Docker. |
| `kubernetes` | Executa o BuildKit em um cluster Kubernetes configurado para isso. |
| `remote` | Conecta-se a um serviço BuildKit remoto. |
| Cloud | Serviço de build remoto apresentado na aula; recursos e disponibilidade dependem da configuração e do serviço contratado. |

Plataformas disponíveis, cache e modos de exportação variam conforme o driver e o ambiente. Em máquinas com suporte adequado, QEMU pode viabilizar emulação de algumas arquiteturas; também é possível usar nós nativos ou compilação cruzada.

### Criar e inspecionar um builder

```bash
docker buildx create --name meu-builder --driver docker-container
docker buildx ls
docker buildx inspect meu-builder --bootstrap
```

Um builder recém-criado pode aparecer como `inactive` até ser inicializado. `--bootstrap` solicita sua inicialização. Para usá-lo explicitamente:

```bash
docker buildx build --builder meu-builder -t meu-app:1.0 --load .
```

`docker buildx inspect` examina o builder. `docker image inspect meu-app:1.0` examina uma imagem disponível localmente; nomes de builders e de imagens são recursos diferentes.

### Onde o resultado fica?

Com o driver `docker-container`, um build sem saída definida pode permanecer somente no cache. Selecione o destino de acordo com a tarefa:

- `--load`: carrega o resultado no armazenamento local, sujeito ao suporte do driver e do armazenamento de imagens.
- `--push`: publica o resultado em um registro.
- `--output`: exporta em um formato ou destino configurado.

A capacidade de carregar índices multiplataforma localmente depende da configuração do armazenamento de imagens. Para o exemplo deste guia, o registro é o destino do índice.

## 6. Builds multiplataforma

Uma plataforma combina sistema operacional e arquitetura, como `linux/amd64`, `linux/arm64` ou `windows/amd64`. Uma tag pode identificar um índice que aponta para imagens diferentes, permitindo que ambientes compatíveis escolham a variante adequada.

```bash
docker buildx build --builder meu-builder \
  --platform linux/amd64,linux/arm64 \
  -t SEU_USUARIO/meu-app:1.0-linux --push .
```

Substitua o nome de usuário e o repositório. A lista de plataformas deve ser um único argumento, sem espaço após a vírgula. O builder precisa conseguir processar as plataformas solicitadas.

## 7. Manifesto, índice, configuração e camadas

Um **manifesto de imagem** descreve uma variante e referencia sua configuração e suas camadas por digest. O **índice de imagem** reúne descritores de manifestos para diferentes plataformas. Um digest identifica conteúdo; uma tag é uma referência que pode ser atualizada.

```text
Tag 1.0 -> índice
           |-> manifesto linux/amd64 -> configuração e camadas
           |-> manifesto linux/arm64 -> configuração e camadas
           `-> manifesto windows/amd64 -> configuração e camadas
```

Para inspecionar o índice publicado de uma imagem conhecida:

```bash
docker buildx imagetools inspect eclipse-temurin:latest
```

A saída pode listar plataformas Linux e Windows, versões do sistema operacional e entradas `unknown/unknown`. Quando identificadas como `attestation-manifest`, essas últimas representam metadados de atestação associados a uma imagem, e não plataformas adicionais. Variantes e metadados de uma tag podem mudar.

Para inspecionar uma imagem local:

```bash
docker image inspect meu-app:1.0
```

A inspeção local e a inspeção do índice no registro respondem a perguntas diferentes. Um arquivo JSON pode ser formatado pelo comando **Formatar documento** do editor.

### Arquivo de imagem exportado

Quando uma imagem foi exportada para um arquivo `test.tar`, por exemplo, seus metadados e blobs podem ser examinados ao extrair o arquivo:

```bash
mkdir -p image
tar -xf test.tar -C image
```

A estrutura dos arquivos depende do formato de exportação. Os blobs são artefatos gerados; inclua-os no controle de versão apenas quando houver um motivo para isso.

## 8. Windows Containers e build Windows

Containers Windows requerem imagens base Windows; uma imagem Alpine Linux não fornece uma variante `windows/amd64`. Para executar containers Windows, é necessário um host e runtime Windows compatíveis com a imagem e com o modo de isolamento. Conforme o material apresentado, Docker Desktop pode alternar entre mecanismos Linux e Windows em ambientes suportados.

Um Dockerfile mínimo:

```dockerfile
FROM mcr.microsoft.com/windows/nanoserver:ltsc2022
CMD ["cmd.exe", "/c", "echo hello"]
```

Um builder Linux conseguiu publicar esse exemplo específico sem executar comandos Windows durante o build, pois ele contém apenas `FROM` e `CMD`. Isso não comprova que um container Windows possa ser executado em um host Linux. Builds que usam instruções `RUN` Windows exigem capacidade de execução apropriada.

O tutorial da aula descreve configuração com Windows Pro/Enterprise e recursos Windows. Não é seguro generalizar que toda mudança de modo exija reinstalação: verifique os requisitos aplicáveis na [documentação do Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/) e na [documentação da Microsoft](https://learn.microsoft.com/en-us/virtualization/windowscontainers/quick-start/set-up-environment). A compatibilidade e os recursos disponíveis dependem da edição do Windows, modo de instalação e configuração.

## 9. Prática: índice personalizado Linux e Windows

**Objetivo:** publicar as variantes separadamente e combiná-las sob a tag `1.0`. Os comandos usam Bash e pressupõem Docker, Buildx, acesso ao registro e permissões de publicação. Substitua `SEU_USUARIO` pelo namespace autorizado e `meu-app` pelo repositório.

### 9.1 Organize os contextos

```bash
mkdir -p multi-platform/linux multi-platform/windows
```

Crie `multi-platform/linux/Dockerfile`:

```dockerfile
FROM alpine
```

Crie `multi-platform/windows/Dockerfile`:

```dockerfile
FROM mcr.microsoft.com/windows/nanoserver:ltsc2022
CMD ["cmd.exe", "/c", "echo hello"]
```

### 9.2 Autentique e publique as variantes

```bash
docker login
cd multi-platform/linux
docker buildx build --platform linux/amd64,linux/arm64 \
  -t SEU_USUARIO/meu-app:1.0-linux --push .
```

```bash
cd ../windows
docker buildx build --platform windows/amd64 \
  -t SEU_USUARIO/meu-app:1.0-windows --push .
```

Use um builder com suporte adequado. Para o exemplo Windows mínimo, o resultado da construção não é evidência de execução em Windows.

### 9.3 Confira as fontes e consolide

```bash
docker buildx imagetools inspect SEU_USUARIO/meu-app:1.0-linux
docker buildx imagetools inspect SEU_USUARIO/meu-app:1.0-windows
```

Após confirmar as plataformas, crie o índice final:

```bash
docker buildx imagetools create -t SEU_USUARIO/meu-app:1.0 \
  SEU_USUARIO/meu-app:1.0-linux \
  SEU_USUARIO/meu-app:1.0-windows

docker buildx imagetools inspect SEU_USUARIO/meu-app:1.0
```

O resultado esperado contém `linux/amd64`, `linux/arm64` e `windows/amd64`. `imagetools create` publica o índice; não há necessidade de executar `docker push` adicional para esse resultado.

### 9.4 Diagnóstico de erros

- **`requires 1 argument`:** confira o contexto `.` ao final e remova espaços na lista de plataformas.
- **`no match for platform in manifest`:** a imagem base não oferece a plataforma solicitada; use uma base adequada ao sistema e à arquitetura.
- **`push access denied`:** verifique login, namespace, repositório e permissões.
- **Tag Linux exibindo Windows:** a tag pode ter sido sobrescrita. Publique novamente cada variante na tag correta e recrie o índice final.
- **Índice sem uma plataforma após atualizar a fonte:** recrie o índice. Tags podem mudar, mas um índice já publicado não é atualizado automaticamente.

Os exemplos mínimos acima não implementam uma aplicação funcional equivalente em Windows e Linux. Para produção, construa e teste o mesmo produto para cada plataforma que pretende oferecer.

## 10. Modelos de distribuição multiplataforma

**Complemento:** a grade inclui uma aula com esse título, mas seus slides ou detalhes não foram fornecidos. Em termos gerais, uma distribuição pode publicar variantes específicas sob tags separadas e reuni-las em uma tag comum via índice, ou construir e publicar diretamente um índice com `buildx build --platform ... --push` quando o ambiente de build suporta todas as variantes. A escolha depende dos builders, dos sistemas operacionais e do fluxo de CI/CD.

Independentemente do modelo, teste cada variante e trate as tags como referências mutáveis. Para reproduzibilidade, o consumidor pode fixar um digest apropriado; uma atualização de tag deve passar pelo processo de validação e deploy.

## 11. Revisão e exercícios

1. Qual a diferença entre builder, BuildKit e Dockerfile?
2. Por que a ordem das instruções pode afetar o aproveitamento do cache?
3. Qual a diferença entre manifesto de imagem e índice multiplataforma?
4. O que acontece com um índice já publicado quando uma tag de origem é atualizada?
5. Por que um build Windows mínimo pode ser publicado sem comprovar que sua execução funciona no ambiente Linux?
6. Crie um índice apenas com Linux amd64 e arm64 e confira os manifestos com `imagetools inspect`.

## Referências

- [Documentação Docker: BuildKit](https://docs.docker.com/build/buildkit/)
- [Docker Build drivers](https://docs.docker.com/build/builders/drivers/)
- [Docker: builds multiplataforma](https://docs.docker.com/build/building/multi-platform/)
- [Docker Buildx imagetools](https://docs.docker.com/reference/cli/docker/buildx/imagetools/)
- [OCI Image Specification](https://github.com/opencontainers/image-spec)
- [Microsoft: configuração de Windows Containers](https://learn.microsoft.com/en-us/virtualization/windowscontainers/quick-start/set-up-environment)

Base: materiais e exercícios compartilhados das aulas. Os exemplos de Dockerfile de aplicação, diagnóstico e distribuição são complementares.
