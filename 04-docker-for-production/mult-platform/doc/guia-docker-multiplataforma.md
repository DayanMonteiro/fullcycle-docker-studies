# Criando uma imagem Docker multiplataforma

Este guia mostra como publicar uma única tag no Docker Hub com variantes para Linux (`amd64` e `arm64`) e Windows (`amd64`). Cada variante tem seu próprio manifesto; um índice reúne as referências sob uma tag comum.

## Pré-requisitos

- Docker e Docker Buildx disponíveis, acesso à internet e conta no Docker Hub.
- Permissão para publicar em um repositório da conta.
- Um builder capaz de produzir as plataformas Linux solicitadas. Consulte `docker buildx ls`; builds com comandos de outras arquiteturas podem exigir emulação ou builders nativos.
- Um terminal Bash, como Linux, WSL ou Git Bash. Os comandos abaixo usam sua sintaxe.

A imagem Windows deste exemplo contém apenas `FROM` e `CMD`. Um builder Linux pode conseguir publicá-la sem executar processos Windows. Para instruções `RUN` Windows ou para executar o container, use um ambiente e runtime Windows compatíveis. No Windows Home, Docker Desktop executa containers Linux, mas não oferece suporte a execução de Windows Containers.

## 1. Preparar diretórios e Dockerfiles

Em um diretório de trabalho, execute:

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

Os diretórios são contextos de build separados. Alpine fornece a base Linux; Nano Server fornece a base Windows. Em uma aplicação real, cada variante precisa conter os artefatos apropriados para sua plataforma.

## 2. Entrar no Docker Hub

```bash
docker login
docker buildx ls
```

Nos comandos seguintes, substitua `SEU_USUARIO` pelo seu usuário ou namespace autorizado e `meu-app` pelo repositório desejado. O repositório deve estar acessível para publicação.

## 3. Construir e publicar a imagem Linux

A partir do diretório que contém `multi-platform`:

```bash
cd multi-platform/linux

docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t SEU_USUARIO/meu-app:1.0-linux \
  --push .
```

A lista de plataformas não tem espaço após a vírgula. `--push` publica o resultado no registro; o ponto final indica o contexto atual.

Confira as variantes:

```bash
docker buildx imagetools inspect SEU_USUARIO/meu-app:1.0-linux
```

Procure por `linux/amd64` e `linux/arm64`.

## 4. Construir e publicar a imagem Windows

Do diretório `multi-platform/linux`, acesse a pasta Windows:

```bash
cd ../windows

docker buildx build \
  --platform windows/amd64 \
  -t SEU_USUARIO/meu-app:1.0-windows \
  --push .
```

Confira a plataforma publicada:

```bash
docker buildx imagetools inspect SEU_USUARIO/meu-app:1.0-windows
```

Procure por `windows/amd64`. A saída pode incluir `OSVersion`, relevante para a compatibilidade com o host e o modo de isolamento Windows.

## 5. Criar o índice multiplataforma

Combine as tags de origem em uma terceira tag:

```bash
docker buildx imagetools create \
  -t SEU_USUARIO/meu-app:1.0 \
  SEU_USUARIO/meu-app:1.0-linux \
  SEU_USUARIO/meu-app:1.0-windows
```

Esse comando publica o índice no registro. As imagens de origem já devem ter sido publicadas.

## 6. Validar o resultado

```bash
docker buildx imagetools inspect SEU_USUARIO/meu-app:1.0
```

A saída deve apresentar:

```text
Platform: linux/amd64
Platform: linux/arm64
Platform: windows/amd64
```

Entradas `unknown/unknown` identificadas como `attestation-manifest` são metadados de atestação, não plataformas extras. Confira também a tag `1.0` na seção **Tags** do repositório no Docker Hub.

Uma tag é uma referência que pode mudar; o digest identifica um conteúdo específico. Se uma tag de origem for atualizada, recrie o índice `1.0` para incluir o novo conteúdo.

## 7. Problemas comuns

- **Tag Linux aponta para Windows:** o build Windows pode ter sido publicado com a tag errada. Republique cada imagem com sua respectiva tag e recrie o índice.
- **`no match for platform in manifest`:** a imagem base não oferece a plataforma solicitada. Use uma base compatível com o sistema operacional e a arquitetura.
- **`push access denied`:** confira o login, o namespace, o repositório e as permissões.
- **`requires 1 argument`:** confira se há um único argumento de contexto, como `.` ao final, e se não existe espaço indevido na lista de plataformas.

Essas imagens são exemplos mínimos de publicação: a presença de múltiplas plataformas no índice não garante que uma aplicação tenha o mesmo comportamento ou tenha sido testada em todas elas.
