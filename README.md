# Pro Guard Keygen

> Gerador de dicionário para ofuscação [ProGuard](https://www.guardsquare.com/proguard) — palavras únicas, comprimento variável e estilo camelCase aleatório.

## Funcionalidades

- Gera a quantidade solicitada de palavras únicas, com comprimentos aleatórios dentro do intervalo informado.
- Usa apenas letras ASCII: a primeira é sempre minúscula, e cada uma das demais tem 40% de chance de ser maiúscula na geração.
- Rejeita pedidos impossíveis: por exemplo, há apenas 26 palavras distintas de uma letra.
- Salva `output.txt` ao lado do executável, com cabeçalho e até 10 palavras por linha. Cada execução bem-sucedida substitui o arquivo anterior.

---

## Exemplo de output

```
# +----------------------------------+
# |    Pro Guard Keygen  -  By Mk    |
# +----------------------------------+
# Words: 12  |  Length: 5-8

rfbKou nucPmd jWoowL zkXbfb zArzll wTafwd nQecio xVzaoy hAznjk wXzbrd
kPntca zVxsei
```

---

## Build

Requer [Go 1.22 ou superior](https://go.dev/dl/) e GNU Make para compilar. O binário não precisa do Go instalado para rodar.

```sh
make build
```

No Windows, gera `ProGuard Gen.exe`. O recurso do ícone é gerado a partir de `assets/icon.ico` quando estiver ausente ou desatualizado. O primeiro build pode precisar baixar o gerador de recursos.

No Linux e macOS, gera `proguard-gen` sem recursos Windows.

---

## Uso

Use `make run` ou execute o binário diretamente (`& ".\ProGuard Gen.exe"` no PowerShell ou `./proguard-gen` no Linux e macOS) e responda às perguntas:

```
=== Pro Guard Dictionary Generator ===

How many combinations to generate? 100
Minimum word length? 5
Maximum word length? 8

Generating 100 unique words (length 5-8)...

Done! 100 words saved to:
C:\...\output.txt
```
